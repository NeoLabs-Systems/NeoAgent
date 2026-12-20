#include "pcm_resampler.h"

#include <assert.h>
#include <string.h>

// Host test for the same stateful implementation used on the wearable.
static void full_scale_ramp(int16_t a, int16_t b) {
    const int16_t pcm[] = {a, b, a};
    int16_t together[12], split[12];
    pcm_resampler_t state;
    pcm_resampler_init(&state, 12000, 48000);
    assert(pcm_resampler_process(&state, pcm, 3, together) == 12);
    pcm_resampler_init(&state, 12000, 48000);
    assert(pcm_resampler_process(&state, pcm, 1, split) == 4);
    assert(pcm_resampler_process(&state, pcm + 1, 2, split + 4) == 8);
    assert(memcmp(together, split, sizeof(together)) == 0);

    for (size_t i = 0; i < 3; ++i) {
        const int64_t start = i ? pcm[i - 1] : 0;
        for (int fraction = 0; fraction < 4; ++fraction) {
            const int64_t total = (4 - fraction) * start + fraction * (int64_t)pcm[i];
            // Reference rounding toward negative infinity.
            const int64_t expected = total >= 0 ? total / 4 : -((-total + 3) / 4);
            assert(together[i * 4 + fraction] == expected);
        }
    }
}

int main(void) {
    full_scale_ramp(INT16_MIN, INT16_MAX);
    full_scale_ramp(INT16_MAX, INT16_MIN);
    full_scale_ramp(INT16_MIN, INT16_MIN);
    full_scale_ramp(INT16_MAX, INT16_MAX);
    return 0;
}
