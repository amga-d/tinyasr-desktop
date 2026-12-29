// Package asr распознаёт речь дочерним процессом tasr-bin.
package asr

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os/exec"
	"path/filepath"
	"strings"
)

// Session — одно распознавание: Push во время записи, затем Finish или Abort.
type Session struct {
	cmd    *exec.Cmd
	chunks chan []byte
	out    bytes.Buffer
	errOut bytes.Buffer
	done   chan struct{}
}

// Start запускает движок из папки dir. Модель грузится, пока идёт запись.
func Start(dir, lang string) (*Session, error) {
	s := &Session{chunks: make(chan []byte, 8192), done: make(chan struct{})}
	s.cmd = exec.Command(filepath.Join(dir, "tasr-bin"),
		filepath.Join(dir, "models", "en-ru-uk.tzf"),
		filepath.Join(dir, "models", "silero_vad.onnx"),
		lang)
	s.cmd.Stdout, s.cmd.Stderr = &s.out, &s.errOut
	stdin, err := s.cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	if err := s.cmd.Start(); err != nil {
		return nil, fmt.Errorf("движок не запустился, выполни engine/build.sh: %w", err)
	}
	go s.feed(stdin)
	return s, nil
}

func (s *Session) feed(w io.WriteCloser) {
	defer close(s.done)
	defer w.Close()
	for chunk := range s.chunks {
		if _, err := w.Write(chunk); err != nil {
			// Процесс умер: дочитываем канал, ошибку вернёт Finish.
			for range s.chunks {
			}
			return
		}
	}
}

// Push добавляет кусок 16 кГц моно. Срез копируется.
func (s *Session) Push(samples []float32) {
	b := make([]byte, 4*len(samples))
	for i, v := range samples {
		binary.LittleEndian.PutUint32(b[4*i:], math.Float32bits(v))
	}
	s.chunks <- b
}

// Finish дожидается распознавания и возвращает текст.
func (s *Session) Finish() (string, error) {
	close(s.chunks)
	<-s.done
	if err := s.cmd.Wait(); err != nil {
		return "", fmt.Errorf("tasr-bin: %w: %s", err, strings.TrimSpace(s.errOut.String()))
	}
	var words []string
	sc := bufio.NewScanner(&s.out)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		var line []struct {
			Text string `json:"text"`
		}
		if err := json.Unmarshal(sc.Bytes(), &line); err != nil {
			return "", err
		}
		for _, w := range line {
			words = append(words, w.Text)
		}
	}
	return strings.Join(words, " "), sc.Err()
}

// Abort бросает запись без результата.
func (s *Session) Abort() {
	_ = s.cmd.Process.Kill()
	close(s.chunks)
	<-s.done
	_ = s.cmd.Wait()
}
