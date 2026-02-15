#!/bin/bash
cd "$(dirname "$0")"
export LD_LIBRARY_PATH="${PWD}/whisper.cpp/build/src:${PWD}/whisper.cpp/build/ggml/src:${LD_LIBRARY_PATH}"
# Suppress ALSA/JACK warnings
exec ./whisper-keyboard "$@" 2> >(grep -v "ALSA\|jack\|JackShmReadWritePtr" >&2)
