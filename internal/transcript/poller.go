package transcript

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"time"
)

const (
	priceInputPerToken         = 3.0 / 1_000_000
	priceOutputPerToken        = 15.0 / 1_000_000
	priceCacheReadPerToken     = 0.30 / 1_000_000
	priceCacheCreationPerToken = 3.75 / 1_000_000
)

type Usage struct {
	Input         int
	Output        int
	CacheRead     int
	CacheCreation int
}

func (u Usage) EstCost() float64 {
	return float64(u.Input)*priceInputPerToken +
		float64(u.Output)*priceOutputPerToken +
		float64(u.CacheRead)*priceCacheReadPerToken +
		float64(u.CacheCreation)*priceCacheCreationPerToken
}

type transcriptLine struct {
	Type    string `json:"type"`
	Message *struct {
		Usage *struct {
			InputTokens         int `json:"input_tokens"`
			OutputTokens        int `json:"output_tokens"`
			CacheReadTokens     int `json:"cache_read_input_tokens"`
			CacheCreationTokens int `json:"cache_creation_input_tokens"`
		} `json:"usage"`
	} `json:"message"`
}

type Poller struct {
	path   string
	offset int64
	usage  Usage
}

func NewPoller(path string) *Poller {
	return &Poller{path: path}
}

func (p *Poller) Poll() (Usage, error) {
	f, err := os.Open(p.path)
	if err != nil {
		return p.usage, err
	}
	defer f.Close()

	if _, err := f.Seek(p.offset, io.SeekStart); err != nil {
		return p.usage, err
	}

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)

	bytesRead := int64(0)
	for scanner.Scan() {
		line := scanner.Bytes()
		bytesRead += int64(len(line)) + 1

		var tl transcriptLine
		if err := json.Unmarshal(line, &tl); err != nil {
			continue
		}
		if tl.Type != "assistant" || tl.Message == nil || tl.Message.Usage == nil {
			continue
		}
		u := tl.Message.Usage
		p.usage.Input += u.InputTokens
		p.usage.Output += u.OutputTokens
		p.usage.CacheRead += u.CacheReadTokens
		p.usage.CacheCreation += u.CacheCreationTokens
	}

	p.offset += bytesRead
	return p.usage, scanner.Err()
}

func (p *Poller) Start(interval time.Duration, onUpdate func(Usage)) func() {
	ticker := time.NewTicker(interval)
	done := make(chan struct{})

	go func() {
		if usage, err := p.Poll(); err == nil {
			onUpdate(usage)
		}
		for {
			select {
			case <-ticker.C:
				if usage, err := p.Poll(); err == nil {
					onUpdate(usage)
				}
			case <-done:
				ticker.Stop()
				return
			}
		}
	}()

	return func() { close(done) }
}
