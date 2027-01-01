// The H.264 encoder of this package: minih264 behind four small functions.
// It allocates once, when a film opens; every film gets an instance of its own.
#define MINIH264_IMPLEMENTATION
#define H264E_SVC_API 0
#define H264E_MAX_THREADS 0
#include "minih264e.h"

#define EXPORT(name) __attribute__((export_name(name)))
#define PAGE 65536

extern unsigned char __heap_base;

static uintptr_t top;
static H264E_persist_t *encoder;
static H264E_scratch_t *scratch;
static H264E_io_yuv_t picture;
static unsigned char *coded;

static void *take(size_t size)
{
    uintptr_t start = (top + 63) & ~(uintptr_t)63;
    size_t have = __builtin_wasm_memory_size(0);
    top = start + size;
    size_t need = (top + PAGE - 1) / PAGE;
    if (need > have && __builtin_wasm_memory_grow(0, need - have) == (size_t)-1)
        return 0;
    return (void *)start;
}

// film_open returns where each picture goes: all of Y, then U, then V, or 0.
EXPORT("film_open") unsigned char *film_open(int width, int height, int key_every)
{
    H264E_create_param_t film = {0};
    int persist, working;
    film.width = width;
    film.height = height;
    film.gop = key_every;
    film.const_input_flag = 1;
    if (H264E_sizeof(&film, &persist, &working))
        return 0;
    top = (uintptr_t)&__heap_base;
    encoder = take(persist);
    scratch = take(working);
    unsigned char *pixels = take(width * height * 3 / 2);
    if (!encoder || !scratch || !pixels || H264E_init(encoder, &film))
        return 0;
    picture.yuv[0] = pixels;
    picture.yuv[1] = pixels + width * height;
    picture.yuv[2] = pixels + width * height * 5 / 4;
    picture.stride[0] = width;
    picture.stride[1] = picture.stride[2] = width / 2;
    return pixels;
}

// film_add encodes the picture and returns the size of the result, or -1.
// The quantizer is fixed: 10 is almost lossless, 51 is mush.
EXPORT("film_add") int film_add(int quantizer)
{
    H264E_run_param_t run = {0};
    int size = 0;
    run.qp_min = run.qp_max = quantizer;
    return H264E_encode(encoder, scratch, &run, &picture, &coded, &size) ? -1 : size;
}

// film_coded is where the last result lies.
EXPORT("film_coded") unsigned char *film_coded(void) { return coded; }
