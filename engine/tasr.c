// tasr-bin model.tzf vad.onnx lang [live] < audio.f32le
// stdout: JSON-массивы слов (чистовой проход), по строке на кусок.
// С "live" добавляются строки "L <JSON-массив событий>" потокового режима.
#include <stdio.h>
#include <string.h>
#include <sys/sysctl.h>
#include <unistd.h>
#include "tinyasr.h"

static void drain(tinyasr_file *f) {
    const char *j;
    while ((j = tinyasr_file_next(f))) puts(j);
}

int main(int argc, char **argv) {
    if (argc != 4 && !(argc == 5 && strcmp(argv[4], "live") == 0)) return 2;
    char err[512];
    tinyasr_models *m = tinyasr_load_file(argv[1], argv[2], err, sizeof err);
    if (!m) { fprintf(stderr, "%s\n", err); return 1; }
    int cores = 1;
    size_t len = sizeof cores;
    sysctlbyname("hw.perflevel0.physicalcpu", &cores, &len, NULL, 0);
    tinyasr_set_threads(m, cores);
    tinyasr_file *f = tinyasr_file_new(m, argv[3], 0, err, sizeof err);
    if (!f) { fprintf(stderr, "%s\n", err); return 1; }
    tinyasr_session *live = NULL;
    if (argc == 5) {
        live = tinyasr_session_new(m, argv[3], NULL, 0, 0, err, sizeof err);
        if (!live) { fprintf(stderr, "%s\n", err); return 1; }
    }
    // read, а не fread: кусок нужен сразу, как пришёл, а не когда наберётся буфер.
    static float buf[16000];
    size_t have = 0;
    ssize_t got;
    while ((got = read(0, (char *)buf + have, sizeof buf - have)) > 0) {
        have += got;
        size_t n = have / sizeof(float);
        tinyasr_file_push(f, buf, n);
        drain(f);
        if (live) {
            const char *events = tinyasr_session_push(live, buf, n);
            if (events && strcmp(events, "[]") != 0) printf("L %s\n", events);
            fflush(stdout);
        }
        have -= n * sizeof(float);
        memmove(buf, buf + n, have);
    }
    tinyasr_file_finish(f);
    drain(f);
    if (live) {
        // Последняя фраза без паузы становится окончательной только здесь.
        const char *events = tinyasr_session_finish(live);
        if (events && strcmp(events, "[]") != 0) printf("L %s\n", events);
    }
    tinyasr_session_free(live);
    tinyasr_file_free(f);
    tinyasr_free(m);
    return 0;
}
