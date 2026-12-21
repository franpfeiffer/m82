#!/bin/sh
set -e
cd "$(dirname "$0")"
v=7.1
if [ ! -d "ffmpeg-$v" ]; then
    curl -fsSL "https://ffmpeg.org/releases/ffmpeg-$v.tar.xz" | tar -xJ
fi
docker run --rm -u "$(id -u):$(id -g)" -v "$PWD:/src" -w /src emscripten/emsdk:latest sh -c "
    cd ffmpeg-$v &&
    emconfigure ./configure --cc=emcc --cxx=em++ --ar=emar --ranlib=emranlib --nm=emnm \
        --target-os=none --arch=x86_32 --enable-cross-compile --disable-asm --disable-inline-asm \
        --disable-programs --disable-doc --disable-debug --disable-runtime-cpudetect --disable-autodetect \
        --disable-everything --disable-pthreads --disable-network \
        --disable-avformat --disable-avfilter --disable-avdevice --disable-swresample --disable-swscale \
        --enable-decoder=h264 --extra-cflags='-O3 -msimd128' &&
    emmake make -j\$(nproc) libavcodec/libavcodec.a libavutil/libavutil.a &&
    cd .. &&
    emcc -O3 -msimd128 -Iffmpeg-$v h264.c ffmpeg-$v/libavcodec/libavcodec.a ffmpeg-$v/libavutil/libavutil.a \
        -sSTANDALONE_WASM --no-entry -sALLOW_MEMORY_GROWTH=1 -sINITIAL_MEMORY=33554432 \
        -sEXPORTED_FUNCTIONS=_h264_open,_h264_send,_h264_receive,_h264_width,_h264_height,_h264_pts,_h264_color,_h264_close,_malloc,_free \
        -o h264.wasm
"
mv h264.wasm ../../ui/h264.wasm
