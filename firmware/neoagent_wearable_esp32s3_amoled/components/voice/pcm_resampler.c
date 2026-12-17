#include "pcm_resampler.h"

#include <string.h>

#define Q16_ONE (1u << 16)

void pcm_resampler_init(pcm_resampler_t *resampler, uint32_t in_rate, uint32_t out_rate) {
    memset(resampler, 0, sizeof(*resampler));
    resampler->passthrough = in_rate == out_rate;
    resampler->lowpass = in_rate > out_rate;
    resampler->step_q16 = (uint32_t)(((uint64_t)in_rate << 16) / out_rate);
}

size_t pcm_resampler_max_output(uint32_t in_rate, uint32_t out_rate, size_t in_samples) {
    return (size_t)(((uint64_t)in_samples * out_rate + in_rate - 1) / in_rate) + 2;
}

size_t pcm_resampler_process(pcm_resampler_t *resampler, const int16_t *in, size_t in_samples, int16_t *out) {
    if (resampler->passthrough) {
        memcpy(out, in, in_samples * sizeof(int16_t));
        return in_samples;
    }
    size_t written = 0;
    for (size_t i = 0; i < in_samples; ++i) {
        int32_t current = in[i];
        if (resampler->lowpass) {
            // [1 2 1] / 4: about -12 dB at a third of the input rate.
            const int32_t filtered = (resampler->history[0] + (2 * resampler->history[1]) + current) / 4;
            resampler->history[0] = resampler->history[1];
            resampler->history[1] = current;
            current = filtered;
        }
        while (resampler->pos_q16 < Q16_ONE) {
            // Nonnegative weights sum to 65536, so a blend of any two
            // int16_t samples (including opposite peaks) still fits int32_t.
            const int32_t next_weight = (int32_t)resampler->pos_q16;
            const int32_t prev_weight = (int32_t)Q16_ONE - next_weight;
            const int32_t weighted = prev_weight * resampler->prev + next_weight * current;
            out[written++] = (int16_t)(weighted >> 16);
            resampler->pos_q16 += resampler->step_q16;
        }
        resampler->pos_q16 -= Q16_ONE;
        resampler->prev = current;
    }
    return written;
}
