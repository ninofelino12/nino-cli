#!/bin/bash

# ==============================================================================
# Arduino-CLI Management Script for ESP32 and ESP8266
# ==============================================================================

# Board Manager URLs
ESP32_URL="https://raw.githubusercontent.com/espressif/arduino-esp32/gh-pages/package_esp32_index.json"
ESP8266_URL="https://arduino.esp8266.com/stable/package_esp8266com_index.json"

# Default FQBNs (Fully Qualified Board Names)
# You can change these to match your specific hardware
FQBN_ESP32="esp32:esp32:esp32"
FQBN_ESP8266="esp8266:esp8266:nodemcuv2"

# Check if arduino-cli is installed
if ! command -v arduino-cli &> /dev/null; then
    echo "Error: arduino-cli not found. Please install it first."
    exit 1
fi

setup() {
    echo "Updating index..."
    arduino-cli core update-index --additional-urls "$ESP32_URL,$ESP8266_URL"
    
    echo "Installing ESP32 core..."
    arduino-cli core install esp32:esp32 --additional-urls "$ESP32_URL"
    
    echo "Installing ESP8266 core..."
    arduino-cli core install esp8266:esp8266 --additional-urls "$ESP8266_URL"
    
    echo "Setup complete!"
}

compile() {
    local board=$1
    local sketch=$2
    local fqbn=""

    case $board in
        esp32) fqbn=$FQBN_ESP32 ;;
        esp8266) fqbn=$FQBN_ESP8266 ;;
        *) echo "Invalid board. Use 'esp32' or 'esp8266'"; return 1 ;;
    esac

    if [ -z "$sketch" ]; then
        echo "Error: Sketch path required."
        return 1
    fi

    echo "Compiling $sketch for $fqbn..."
    arduino-cli compile --fqbn "$fqbn" "$sketch"
}

upload() {
    local board=$1
    local sketch=$2
    local port=$3
    local fqbn=""

    case $board in
        esp32) fqbn=$FQBN_ESP32 ;;
        esp8266) fqbn=$FQBN_ESP8266 ;;
        *) echo "Invalid board. Use 'esp32' or 'esp8266'"; return 1 ;;
    esac

    if [ -z "$sketch" ] || [ -z "$port" ]; then
        echo "Error: Sketch path and port required."
        echo "Usage: $0 upload <board> <sketch> <port>"
        return 1
    fi

    echo "Uploading $sketch to $fqbn on $port..."
    arduino-cli upload -p "$port" --fqbn "$fqbn" "$sketch"
}

list_boards() {
    echo "Connected boards:"
    arduino-cli board list
}

usage() {
    echo "Usage: $0 {setup|compile|upload|list|usage}"
    echo "  setup                             - Install ESP32/ESP8266 cores"
    echo "  compile <esp32|esp8266> <sketch>  - Compile a sketch"
    echo "  upload <esp32|esp8266> <sketch> <port> - Upload a sketch"
    echo "  list                              - List connected boards"
}

case $1 in
    setup) setup ;;
    compile) compile "$2" "$3" ;;
    upload) upload "$2" "$3" "$4" ;;
    list) list_boards ;;
    *) usage ;;
esac
