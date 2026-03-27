package applog

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"gopkg.in/natefinch/lumberjack.v2"
)

const (
	// DefaultFilename is the primary server log file (rotated by lumberjack).
	DefaultFilename = "caravela-ai.log"

	// Rotation: when the active log exceeds MaxSizeMB, it is renamed and a new file is started.
	MaxSizeMB    = 10
	MaxBackups  = 5
	CompressOld = false
	// MaxAgeDays removes rotated backups older than this many days (0 = disable age-based pruning).
	MaxAgeDays = 7

	DefaultTailBytes = 512 * 1024
	MaxTailBytesCap  = 4 * 1024 * 1024

	MaxTailLinesCap = 50000
	MaxReadForLines = 2 * 1024 * 1024

	// MaxTotalLogBytes is the combined size of caravela-ai.log* before we auto-clear (active + rotated backups).
	MaxTotalLogBytes = 100 * 1024 * 1024

	autoClearInterval = 1 * time.Minute
)

var (
	mu     sync.RWMutex
	writer *lumberjack.Logger
)

func newLogger() *lumberjack.Logger {
	return &lumberjack.Logger{
		Filename:   DefaultFilename,
		MaxSize:    MaxSizeMB,
		MaxBackups: MaxBackups,
		MaxAge:     MaxAgeDays,
		Compress:   CompressOld,
	}
}

// Init configures stdout + rotating file logging. Safe to call once at process start.
func Init() error {
	mu.Lock()
	defer mu.Unlock()
	writer = newLogger()
	log.SetOutput(io.MultiWriter(os.Stdout, writer))
	return nil
}

// Clear removes the active log and all rotated backups, then reopens the log writer.
// Ongoing log output continues to stdout and the new file.
func Clear() error {
	mu.Lock()
	defer mu.Unlock()
	if writer != nil {
		_ = writer.Close()
	}
	matches, err := filepath.Glob(DefaultFilename + "*")
	if err != nil {
		return fmt.Errorf("glob log files: %w", err)
	}
	for _, p := range matches {
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("remove %s: %w", p, err)
		}
	}
	writer = newLogger()
	log.SetOutput(io.MultiWriter(os.Stdout, writer))
	return nil
}

// ReadTail returns up to maxBytes from the end of the log file, skipping a leading partial line when truncated.
func ReadTail(maxBytes int64) ([]byte, bool, error) {
	mu.RLock()
	defer mu.RUnlock()
	if maxBytes <= 0 {
		maxBytes = DefaultTailBytes
	}
	if maxBytes > MaxTailBytesCap {
		maxBytes = MaxTailBytesCap
	}
	fi, err := os.Stat(DefaultFilename)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, false, nil
		}
		return nil, false, err
	}
	total := fi.Size()
	if total == 0 {
		return nil, false, nil
	}
	truncated := total > maxBytes
	f, err := os.Open(DefaultFilename)
	if err != nil {
		return nil, false, err
	}
	defer f.Close()
	start := int64(0)
	if total > maxBytes {
		start = total - maxBytes
	}
	if _, err := f.Seek(start, io.SeekStart); err != nil {
		return nil, false, err
	}
	data, err := io.ReadAll(f)
	if err != nil {
		return nil, false, err
	}
	if start > 0 {
		if idx := bytes.IndexByte(data, '\n'); idx >= 0 {
			data = data[idx+1:]
		} else {
			data = nil
		}
	}
	return data, truncated, nil
}

// ReadTailLines returns the last maxLines complete lines, reading at most maxRead bytes from the end.
func ReadTailLines(maxLines int, maxRead int64) ([]byte, bool, error) {
	mu.RLock()
	defer mu.RUnlock()
	if maxLines <= 0 {
		return nil, false, fmt.Errorf("maxLines must be positive")
	}
	if maxLines > MaxTailLinesCap {
		maxLines = MaxTailLinesCap
	}
	if maxRead <= 0 {
		maxRead = MaxReadForLines
	}
	if maxRead > MaxTailBytesCap {
		maxRead = MaxTailBytesCap
	}
	fi, err := os.Stat(DefaultFilename)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, false, nil
		}
		return nil, false, err
	}
	total := fi.Size()
	if total == 0 {
		return nil, false, nil
	}
	f, err := os.Open(DefaultFilename)
	if err != nil {
		return nil, false, err
	}
	defer f.Close()
	const chunkSize = 64 * 1024
	var data []byte
	pos := total
	for pos > 0 && bytes.Count(data, []byte{'\n'}) < maxLines && int64(len(data)) < maxRead {
		n := int64(chunkSize)
		if pos < n {
			n = pos
		}
		pos -= n
		chunk := make([]byte, n)
		if _, err := f.ReadAt(chunk, pos); err != nil {
			return nil, false, err
		}
		data = append(chunk, data...)
	}
	if pos > 0 {
		if idx := bytes.IndexByte(data, '\n'); idx >= 0 {
			data = data[idx+1:]
		} else {
			data = nil
		}
	}
	parts := bytes.Split(data, []byte{'\n'})
	truncated := pos > 0 || int64(len(data)) >= maxRead
	if len(parts) > maxLines {
		truncated = true
		parts = parts[len(parts)-maxLines:]
	}
	out := bytes.Join(parts, []byte{'\n'})
	return out, truncated, nil
}

// ParseTailBytes parses the "bytes" query parameter; 0 means use default.
func ParseTailBytes(s string) (int64, error) {
	if s == "" {
		return DefaultTailBytes, nil
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("invalid bytes")
	}
	if n == 0 {
		return DefaultTailBytes, nil
	}
	return n, nil
}

// ParseTailLines parses the "lines" query parameter; 0 means do not use line mode.
func ParseTailLines(s string) (int, error) {
	if s == "" {
		return 0, nil
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("invalid lines")
	}
	return n, nil
}

// TotalLogBytes returns the combined size of all files matching caravela-ai.log* (active + rotations).
func TotalLogBytes() (int64, error) {
	matches, err := filepath.Glob(DefaultFilename + "*")
	if err != nil {
		return 0, err
	}
	var sum int64
	for _, p := range matches {
		fi, err := os.Stat(p)
		if err != nil {
			continue
		}
		sum += fi.Size()
	}
	return sum, nil
}

// StartAutoClearLoop clears all log files when TotalLogBytes exceeds MaxTotalLogBytes. Stops when ctx is done.
func StartAutoClearLoop(ctx context.Context) {
	tryClear := func() {
		n, err := TotalLogBytes()
		if err != nil || n < MaxTotalLogBytes {
			return
		}
		if err := Clear(); err != nil {
			log.Printf("applog: auto-clear failed: %v", err)
			return
		}
		log.Printf("applog: cleared log files (was %d bytes, limit %d bytes)", n, MaxTotalLogBytes)
	}
	tryClear()
	ticker := time.NewTicker(autoClearInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			tryClear()
		}
	}
}
