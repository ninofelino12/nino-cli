package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"time"

	"nino-cli/internal/config"
)

type geminiModel struct {
	Name        string `json:"name"`
	DisplayName string `json:"displayName"`
}

type geminiChatMessage struct {
	Role string `json:"role"`
	Text string `json:"text"`
}

type geminiChatRequest struct {
	Model    string             `json:"model"`
	Messages []geminiChatMessage `json:"messages"`
}

type geminiConnectRequest struct {
	Model string `json:"model"`
}

var (
	geminiMu       sync.Mutex
	geminiConn     bool
	geminiModelSel = "gemini-3.5-flash"
	geminiErr      string
)

func geminiKey() string {
	cfg, _, _ := config.Load()
	if cfg.Gemini != "" {
		return cfg.Gemini
	}
	if v := os.Getenv("GEMINI_API_KEY"); v != "" {
		return v
	}
	if v := config.EnvFileValue("GEMINI_API_KEY"); v != "" {
		return v
	}
	return ""
}

func setCORS(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
}

type geminiModelsResp struct {
	Models []struct {
		Name                       string   `json:"name"`
		DisplayName                string   `json:"displayName"`
		SupportedGenerationMethods []string `json:"supportedGenerationMethods"`
	} `json:"models"`
}

func fetchGeminiModels(key string) ([]geminiModel, error) {
	u := "https://generativelanguage.googleapis.com/v1beta/models?key=" + url.QueryEscape(key)
	resp, err := http.Get(u)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("models request failed: %s", strings.TrimSpace(string(body)))
	}
	var r geminiModelsResp
	if err := json.Unmarshal(body, &r); err != nil {
		return nil, err
	}
	bad := []string{"tts", "image", "nano", "omni", "transcribe", "computer", "robotics", "antigravity", "deep-research", "lyria"}
	var out []geminiModel
	for _, m := range r.Models {
		name := strings.TrimPrefix(m.Name, "models/")
		low := strings.ToLower(name)
		if !strings.Contains(low, "gemini") {
			continue
		}
		hasGen := false
		for _, meth := range m.SupportedGenerationMethods {
			if meth == "generateContent" {
				hasGen = true
			}
		}
		if !hasGen {
			continue
		}
		skip := false
		for _, b := range bad {
			if strings.Contains(low, b) {
				skip = true
				break
			}
		}
		if skip {
			continue
		}
		out = append(out, geminiModel{Name: name, DisplayName: m.DisplayName})
	}
	return out, nil
}

func runShellCommand(cmdStr string) (string, int, error) {
	if strings.TrimSpace(cmdStr) == "" {
		return "", -1, fmt.Errorf("empty command")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	var c *exec.Cmd
	if runtime.GOOS == "windows" {
		c = exec.CommandContext(ctx, "cmd", "/C", cmdStr)
	} else {
		c = exec.CommandContext(ctx, "sh", "-c", cmdStr)
	}
	var out bytes.Buffer
	c.Stdout = &out
	c.Stderr = &out
	err := c.Run()
	code := 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			code = exitErr.ExitCode()
		} else {
			return out.String(), -1, err
		}
	}
	return out.String(), code, nil
}

type geminiExecRequest struct {
	Command string `json:"command"`
}

func handleGeminiExec(w http.ResponseWriter, r *http.Request) {
	setCORS(w)
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodPost {
		writeJSON(w, crudResponse{OK: false, Error: "method not allowed"})
		return
	}
	var req geminiExecRequest
	_ = json.NewDecoder(r.Body).Decode(&req)
	out, code, err := runShellCommand(req.Command)
	res := map[string]any{"command": req.Command, "output": out, "exitCode": code}
	if err != nil {
		res["error"] = err.Error()
	}
	writeJSON(w, crudResponse{OK: true, Data: res})
}

func handleGeminiStatus(w http.ResponseWriter, r *http.Request) {
	setCORS(w)
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	key := geminiKey()
	geminiMu.Lock()
	connected := geminiConn
	model := geminiModelSel
	lastErr := geminiErr
	geminiMu.Unlock()
	writeJSON(w, crudResponse{OK: true, Data: map[string]any{
		"connected": connected,
		"model":     model,
		"error":     lastErr,
		"hasKey":    key != "",
	}})
}

func handleGeminiConnect(w http.ResponseWriter, r *http.Request) {
	setCORS(w)
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodPost {
		writeJSON(w, crudResponse{OK: false, Error: "method not allowed"})
		return
	}
	var req geminiConnectRequest
	_ = json.NewDecoder(r.Body).Decode(&req)

	key := geminiKey()
	if key == "" {
		geminiMu.Lock()
		geminiConn = false
		geminiErr = "GEMINI_API_KEY not set"
		geminiMu.Unlock()
		writeJSON(w, crudResponse{OK: false, Error: geminiErr})
		return
	}
	_, err := fetchGeminiModels(key)
	geminiMu.Lock()
	if err != nil {
		geminiConn = false
		geminiErr = err.Error()
	} else {
		geminiConn = true
		geminiErr = ""
		if req.Model != "" {
			geminiModelSel = req.Model
		}
	}
	connected := geminiConn
	lastErr := geminiErr
	model := geminiModelSel
	geminiMu.Unlock()
	if !connected {
		writeJSON(w, crudResponse{OK: false, Error: lastErr})
		return
	}
	writeJSON(w, crudResponse{OK: true, Data: map[string]any{"connected": connected, "model": model, "error": lastErr}})
}

func handleGeminiDisconnect(w http.ResponseWriter, r *http.Request) {
	setCORS(w)
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodPost {
		writeJSON(w, crudResponse{OK: false, Error: "method not allowed"})
		return
	}
	geminiMu.Lock()
	geminiConn = false
	geminiMu.Unlock()
	writeJSON(w, crudResponse{OK: true, Data: map[string]any{"connected": false}})
}

func handleGeminiModels(w http.ResponseWriter, r *http.Request) {
	setCORS(w)
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	key := geminiKey()
	if key == "" {
		writeJSON(w, crudResponse{OK: false, Error: "GEMINI_API_KEY not set"})
		return
	}
	models, err := fetchGeminiModels(key)
	if err != nil {
		writeJSON(w, crudResponse{OK: false, Error: err.Error()})
		return
	}
	writeJSON(w, crudResponse{OK: true, Data: models})
}

func handleGeminiChat(w http.ResponseWriter, r *http.Request) {
	setCORS(w)
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodPost {
		writeJSON(w, crudResponse{OK: false, Error: "method not allowed"})
		return
	}
	var req geminiChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, crudResponse{OK: false, Error: err.Error()})
		return
	}
	key := geminiKey()
	if key == "" {
		writeJSON(w, crudResponse{OK: false, Error: "GEMINI_API_KEY not set"})
		return
	}
	geminiMu.Lock()
	connected := geminiConn
	if req.Model != "" {
		geminiModelSel = req.Model
	}
	model := geminiModelSel
	geminiMu.Unlock()
	if !connected {
		writeJSON(w, crudResponse{OK: false, Error: "not connected"})
		return
	}
	if model == "" {
		model = "gemini-3.5-flash"
	}
	type geminiPart struct {
		Text             string `json:"text,omitempty"`
		ThoughtSignature string `json:"thoughtSignature,omitempty"`
		FunctionCall     *struct {
			Name string         `json:"name"`
			Args map[string]any `json:"args"`
			ID   string         `json:"id,omitempty"`
		} `json:"functionCall,omitempty"`
		FunctionResponse *struct {
			Name     string         `json:"name"`
			ID       string         `json:"id,omitempty"`
			Response map[string]any `json:"response"`
		} `json:"functionResponse,omitempty"`
	}
	type geminiContent struct {
		Role  string       `json:"role"`
		Parts []geminiPart `json:"parts"`
	}
	var contents []geminiContent
	for _, m := range req.Messages {
		role := m.Role
		if role != "user" && role != "model" {
			role = "user"
		}
		contents = append(contents, geminiContent{Role: role, Parts: []geminiPart{{Text: m.Text}}})
	}
	if len(contents) == 0 {
		writeJSON(w, crudResponse{OK: false, Error: "messages required"})
		return
	}

	tools := []map[string]any{{
		"functionDeclarations": []map[string]any{{
			"name":        "run_command",
			"description": "Run a shell command on the user's machine and return its output, exit code, and error.",
			"parameters": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"command": map[string]any{"type": "string"},
				},
				"required": []string{"command"},
			},
		}},
	}}

	type cmdResult struct {
		Command  string `json:"command"`
		Output   string `json:"output"`
		ExitCode int    `json:"exitCode"`
		Error    string `json:"error,omitempty"`
	}
	var ranCommands []cmdResult

	u := "https://generativelanguage.googleapis.com/v1beta/models/" + url.PathEscape(model) + ":generateContent?key=" + url.QueryEscape(key)

	type partResp struct {
		Text             string `json:"text"`
		ThoughtSignature string `json:"thoughtSignature"`
		FunctionCall     *struct {
			Name string         `json:"name"`
			Args map[string]any `json:"args"`
			ID   string         `json:"id"`
		} `json:"functionCall"`
	}
	type contentResp struct {
		Parts []partResp `json:"parts"`
	}
	type candidateResp struct {
		Content contentResp `json:"content"`
	}
	type geminiResp struct {
		Candidates []candidateResp `json:"candidates"`
		Error      *struct {
			Message string `json:"message"`
		} `json:"error"`
	}

	reply := ""
	for step := 0; step < 5; step++ {
		body := map[string]any{"contents": contents, "tools": tools}
		b, _ := json.Marshal(body)
		httpReq, err := http.NewRequest("POST", u, bytes.NewReader(b))
		if err != nil {
			writeJSON(w, crudResponse{OK: false, Error: err.Error()})
			return
		}
		httpReq.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(httpReq)
		if err != nil {
			writeJSON(w, crudResponse{OK: false, Error: err.Error()})
			return
		}
		respBody, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			writeJSON(w, crudResponse{OK: false, Error: fmt.Sprintf("gemini error %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))})
			return
		}
		var gr geminiResp
		if err := json.Unmarshal(respBody, &gr); err != nil {
			writeJSON(w, crudResponse{OK: false, Error: err.Error()})
			return
		}
		if gr.Error != nil {
			writeJSON(w, crudResponse{OK: false, Error: gr.Error.Message})
			return
		}
		if len(gr.Candidates) == 0 {
			break
		}
		cand := gr.Candidates[0]
		// Check for function calls
		var calls []partResp
		for _, p := range cand.Content.Parts {
			if p.FunctionCall != nil {
				calls = append(calls, p)
			}
		}
		if len(calls) == 0 {
			// final text
			var texts []string
			for _, p := range cand.Content.Parts {
				if p.Text != "" {
					texts = append(texts, p.Text)
				}
			}
			reply = strings.Join(texts, "\n")
			break
		}
		// Append model content with function calls
		modelParts := make([]geminiPart, 0, len(cand.Content.Parts))
		for _, p := range cand.Content.Parts {
			mp := geminiPart{Text: p.Text, ThoughtSignature: p.ThoughtSignature}
			if p.FunctionCall != nil {
				mp.FunctionCall = &struct {
					Name string         `json:"name"`
					Args map[string]any `json:"args"`
					ID   string         `json:"id,omitempty"`
				}{Name: p.FunctionCall.Name, Args: p.FunctionCall.Args, ID: p.FunctionCall.ID}
			}
			modelParts = append(modelParts, mp)
		}
		contents = append(contents, geminiContent{Role: "model", Parts: modelParts})

		// Execute commands and build function responses
		respParts := make([]geminiPart, 0, len(calls))
		for _, c := range calls {
			cmdStr := ""
			if c.FunctionCall.Args != nil {
				if v, ok := c.FunctionCall.Args["command"]; ok {
					cmdStr = fmt.Sprintf("%v", v)
				}
			}
			out, code, err := runShellCommand(cmdStr)
			res := cmdResult{Command: cmdStr, Output: out, ExitCode: code}
			if err != nil {
				res.Error = err.Error()
			}
			ranCommands = append(ranCommands, res)
			respObj := map[string]any{"output": out, "exitCode": code}
			if err != nil {
				respObj["error"] = err.Error()
			}
			if len(out) > 8000 {
				respObj["output"] = out[:8000] + "\n... (truncated)"
			}
			respParts = append(respParts, geminiPart{FunctionResponse: &struct {
				Name     string         `json:"name"`
				ID       string         `json:"id,omitempty"`
				Response map[string]any `json:"response"`
			}{Name: c.FunctionCall.Name, ID: c.FunctionCall.ID, Response: respObj}})
		}
		contents = append(contents, geminiContent{Role: "user", Parts: respParts})
	}

	writeJSON(w, crudResponse{OK: true, Data: map[string]any{"reply": reply, "commands": ranCommands}})
}
