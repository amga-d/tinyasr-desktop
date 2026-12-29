// tasr-bin model.tzf vad.onnx lang < audio.f32le  →  JSON-массивы слов по строке на кусок
#include <stdio.h>
#include <sys/sysctl.h>
#include "tinyasr.h"

static void drain(tinyasr_file *f) {
    const char *j;
    while ((j = tinyasr_file_next(f))) puts(j);
}

int main(int argc, char **argv) {
    if (argc != 4) return 2;
    char err[512];
    tinyasr_models *m = tinyasr_load_file(argv[1], argv[2], err, sizeof err);
    if (!m) { fprintf(stderr, "%s\n", err); return 1; }
    int cores = 1;
    size_t len = sizeof cores;
    sysctlbyname("hw.perflevel0.physicalcpu", &cores, &len, NULL, 0);
    tinyasr_set_threads(m, cores);
    tinyasr_file *f = tinyasr_file_new(m, argv[3], 0, err, sizeof err);
    if (!f) { fprintf(stderr, "%s\n", err); return 1; }
    static float buf[16000];
    size_t n;
    while ((n = fread(buf, sizeof(float), 16000, stdin))) {
        tinyasr_file_push(f, buf, n);
        drain(f);
    }
    tinyasr_file_finish(f);
    drain(f);
    tinyasr_file_free(f);
    tinyasr_free(m);
    return 0;
}
