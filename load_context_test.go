package koanf

import (
	"context"
	"errors"
	"testing"
)

type contextProvider struct {
	readContextCalls      int
	readBytesContextCalls int
}

func (p *contextProvider) Read() (map[string]any, error) {
	return map[string]any{"legacy": true}, nil
}

func (p *contextProvider) ReadBytes() ([]byte, error) {
	return []byte("legacy"), nil
}

func (p *contextProvider) ReadWithContext(ctx context.Context) (map[string]any, error) {
	p.readContextCalls++
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return map[string]any{"context": true}, nil
}

func (p *contextProvider) ReadBytesWithContext(ctx context.Context) ([]byte, error) {
	p.readBytesContextCalls++
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return []byte("context"), nil
}

type contextTestParser struct{}

func (contextTestParser) Unmarshal([]byte) (map[string]any, error) {
	return map[string]any{"parsed": true}, nil
}

func (contextTestParser) Marshal(map[string]any) ([]byte, error) {
	return nil, nil
}

type legacyProvider struct{}

func (legacyProvider) Read() (map[string]any, error) {
	return map[string]any{"legacy": true}, nil
}

func (legacyProvider) ReadBytes() ([]byte, error) {
	return []byte("legacy"), nil
}

func TestLoadWithContextUsesProviderContextMethods(t *testing.T) {
	p := new(contextProvider)
	k := New(".")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := k.LoadWithContext(ctx, p, nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("LoadWithContext error = %v, want context.Canceled", err)
	}
	if p.readContextCalls != 1 {
		t.Fatalf("ReadWithContext calls = %d, want 1", p.readContextCalls)
	}
	if p.readBytesContextCalls != 0 {
		t.Fatalf("ReadBytesWithContext calls = %d, want 0", p.readBytesContextCalls)
	}

	err = k.LoadWithContext(ctx, p, contextTestParser{})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("LoadWithContext with parser error = %v, want context.Canceled", err)
	}
	if p.readBytesContextCalls != 1 {
		t.Fatalf("ReadBytesWithContext calls = %d, want 1", p.readBytesContextCalls)
	}
}

func TestLoadWithContextFallsBackToProvider(t *testing.T) {
	k := New(".")
	if err := k.LoadWithContext(context.Background(), legacyProvider{}, nil); err != nil {
		t.Fatalf("LoadWithContext with legacy provider = %v", err)
	}
	if got := k.Bool("legacy"); !got {
		t.Fatalf("legacy provider value = %v, want true", got)
	}
}

func TestLoadWithContextLoadsFromProvider(t *testing.T) {
	p := new(contextProvider)
	k := New(".")
	if err := k.LoadWithContext(context.Background(), p, nil); err != nil {
		t.Fatalf("LoadWithContext = %v", err)
	}
	if got := k.Bool("context"); !got {
		t.Fatalf("context provider value = %v, want true", got)
	}

	k = New(".")
	if err := k.LoadWithContext(context.Background(), p, contextTestParser{}); err != nil {
		t.Fatalf("LoadWithContext with parser = %v", err)
	}
	if got := k.Bool("parsed"); !got {
		t.Fatalf("parsed context provider value = %v, want true", got)
	}
}
