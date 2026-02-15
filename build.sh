#!/bin/bash
set -e

echo "Checking system dependencies..."
if ! pkg-config --exists portaudio-2.0; then
    echo "Error: portaudio development package not found"
    echo "Install with: sudo apt install portaudio19-dev"
    exit 1
fi

echo "Initializing git submodules..."
git submodule update --init --recursive

echo "Building whisper.cpp with CUDA support..."
cd whisper.cpp

# Clean previous build
rm -rf build

# Build with CUDA support using CMake
mkdir -p build
cd build
cmake .. -DWHISPER_CUDA=ON -DGGML_CUDA=1
cmake --build . -j 3

cd ..

# Download medium model if not present
if [ ! -f "models/ggml-medium.bin" ]; then
    if [ -f "models/download-ggml-model.sh" ]; then
        bash ./models/download-ggml-model.sh medium
    else
        # Newer whisper.cpp uses different download method
        mkdir -p models
        wget -O models/ggml-medium.bin https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-medium.bin
    fi
fi

cd ..

echo "Initializing Go modules..."
go mod tidy

echo "Building Go application..."
CGO_CFLAGS="-I${PWD}/whisper.cpp/include -I${PWD}/whisper.cpp -I${PWD}/whisper.cpp/ggml/include" \
CGO_LDFLAGS="-L${PWD}/whisper.cpp/build/src -L${PWD}/whisper.cpp/build/ggml/src -lwhisper -lggml -lm -lstdc++ -lcuda -lcublas" \
go build -o whisper-keyboard main.go

echo "Done! Run with: ./whisper-keyboard"
