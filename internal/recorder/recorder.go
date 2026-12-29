// Package recorder пишет микрофон в 16 кГц моно.
package recorder

import "github.com/egoist/mygo/plugins/audiocapture"

type Recording struct{ rec *audiocapture.Recorder }

// Start открывает микрофон. push получает куски звука; срез переиспользуется.
func Start(push func([]float32)) (*Recording, error) {
	rec, err := audiocapture.Open(audiocapture.Options{
		Format:    audiocapture.PresetSpeech,
		HighPass:  true,
		OnSamples: func(s []float32, _ audiocapture.FrameInfo) { push(s) },
	})
	if err != nil {
		return nil, err
	}
	if err := rec.Start(); err != nil {
		_ = rec.Close()
		return nil, err
	}
	return &Recording{rec}, nil
}

// Stop закрывает микрофон; после возврата push больше не вызывается.
func (r *Recording) Stop() error { return r.rec.Close() }

// Level — текущая громкость от 0 (тишина) до 1 (громкая речь).
func (r *Recording) Level() float32 {
	const floor, ceil = -52, -14 // dBFS
	db := r.rec.Level().RMSDB
	return max(0, min(1, (db-floor)/(ceil-floor)))
}
