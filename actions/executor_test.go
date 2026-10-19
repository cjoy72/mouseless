package actions

import (
	"testing"
	"time"

	"github.com/jbensmann/mouseless/config"
	"github.com/jbensmann/mouseless/handlers"
	"github.com/jbensmann/mouseless/keyboard"
)

func TestLayerTimeout(t *testing.T) {
	conf := &config.Config{
		Layers: []*config.Layer{
			{Name: "initial"},
			{
				Name:    "mouse",
				Timeout: 50 * time.Millisecond,
			},
		},
	}

	reloadChan := make(chan struct{}, 1)
	timeoutChan := make(chan struct{}, 1)

	exec := NewExecutor(conf, nil, nil, reloadChan, timeoutChan)

	// Switch to mouse layer
	exec.goToLayer(conf.Layers[1])
	if exec.CurrentLayer().Name != "mouse" {
		t.Fatalf("expected current layer to be mouse, got %s", exec.CurrentLayer().Name)
	}

	// Wait for timeout to signal channel
	select {
	case <-timeoutChan:
		exec.OnLayerTimeout()
	case <-time.After(200 * time.Millisecond):
		t.Fatal("timed out waiting for layer timeout channel signal")
	}

	if exec.CurrentLayer().Name != "initial" {
		t.Fatalf("expected current layer to revert to initial, got %s", exec.CurrentLayer().Name)
	}
}

func TestLayerTimeoutResetOnActivity(t *testing.T) {
	conf := &config.Config{
		Layers: []*config.Layer{
			{Name: "initial"},
			{
				Name:    "mouse",
				Timeout: 80 * time.Millisecond,
			},
		},
	}

	reloadChan := make(chan struct{}, 1)
	timeoutChan := make(chan struct{}, 1)

	exec := NewExecutor(conf, nil, nil, reloadChan, timeoutChan)

	// Switch to mouse layer
	exec.goToLayer(conf.Layers[1])

	// After 40ms, simulate key press and release
	time.Sleep(40 * time.Millisecond)
	exec.HandleEvent(handlers.EventBinding{
		Event: keyboard.Event{Code: 30, IsPress: true},
	})
	exec.HandleEvent(handlers.EventBinding{
		Event: keyboard.Event{Code: 30, IsPress: false},
	})

	// At 70ms from start (30ms after release), should still be in mouse layer
	time.Sleep(30 * time.Millisecond)
	select {
	case <-timeoutChan:
		exec.OnLayerTimeout()
		t.Fatal("layer timed out too early after activity")
	default:
	}

	if exec.CurrentLayer().Name != "mouse" {
		t.Fatalf("expected current layer to still be mouse, got %s", exec.CurrentLayer().Name)
	}

	// Now wait for the reset timeout to expire (80ms after release)
	select {
	case <-timeoutChan:
		exec.OnLayerTimeout()
	case <-time.After(150 * time.Millisecond):
		t.Fatal("timed out waiting for layer timeout after reset")
	}

	if exec.CurrentLayer().Name != "initial" {
		t.Fatalf("expected current layer to revert to initial, got %s", exec.CurrentLayer().Name)
	}
}

func TestLayerTimeoutHeldKey(t *testing.T) {
	conf := &config.Config{
		Layers: []*config.Layer{
			{Name: "initial"},
			{
				Name:    "mouse",
				Timeout: 50 * time.Millisecond,
			},
		},
	}

	reloadChan := make(chan struct{}, 1)
	timeoutChan := make(chan struct{}, 1)

	exec := NewExecutor(conf, nil, nil, reloadChan, timeoutChan)

	// Switch to mouse layer
	exec.goToLayer(conf.Layers[1])

	// Press key and keep it held
	exec.HandleEvent(handlers.EventBinding{
		Event: keyboard.Event{Code: 30, IsPress: true},
	})

	// Wait 100ms
	time.Sleep(100 * time.Millisecond)

	// Timeout should not have triggered because key is held
	select {
	case <-timeoutChan:
		exec.OnLayerTimeout()
		t.Fatal("layer timed out while key was held")
	default:
	}

	if exec.CurrentLayer().Name != "mouse" {
		t.Fatalf("expected layer to remain mouse while key is held, got %s", exec.CurrentLayer().Name)
	}

	// Release key
	exec.HandleEvent(handlers.EventBinding{
		Event: keyboard.Event{Code: 30, IsPress: false},
	})

	// Now timeout should trigger
	select {
	case <-timeoutChan:
		exec.OnLayerTimeout()
	case <-time.After(150 * time.Millisecond):
		t.Fatal("timed out waiting for layer timeout after key release")
	}

	if exec.CurrentLayer().Name != "initial" {
		t.Fatalf("expected layer to revert to initial, got %s", exec.CurrentLayer().Name)
	}
}

func TestComboToggleLayerReleaseFirstKey(t *testing.T) {
	conf := &config.Config{
		Layers: []*config.Layer{
			{Name: "initial"},
			{Name: "mouse"},
		},
	}

	reloadChan := make(chan struct{}, 1)
	timeoutChan := make(chan struct{}, 1)

	exec := NewExecutor(conf, nil, nil, reloadChan, timeoutChan)

	// Simulate combo toggle layer with keys 32 (d) and 33 (f)
	exec.HandleEvent(handlers.EventBinding{
		Event: keyboard.Event{Code: 32, IsPress: true},
		Binding: config.ToggleLayerBinding{
			Layer: "mouse",
			Keys:  []uint16{32, 33},
		},
	})
	exec.HandleEvent(handlers.EventBinding{
		Event:   keyboard.Event{Code: 33, IsPress: true},
		Binding: config.NopBinding{},
	})

	if exec.CurrentLayer().Name != "mouse" {
		t.Fatalf("expected layer to be mouse, got %s", exec.CurrentLayer().Name)
	}

	// Release first key (d)
	exec.HandleEvent(handlers.EventBinding{
		Event: keyboard.Event{Code: 32, IsPress: false},
	})

	// Should immediately return to initial layer
	if exec.CurrentLayer().Name != "initial" {
		t.Fatalf("expected layer to revert to initial after releasing first combo key, got %s", exec.CurrentLayer().Name)
	}

	// Release second key (f)
	exec.HandleEvent(handlers.EventBinding{
		Event: keyboard.Event{Code: 33, IsPress: false},
	})

	if exec.CurrentLayer().Name != "initial" {
		t.Fatalf("expected layer to remain initial after releasing second key, got %s", exec.CurrentLayer().Name)
	}
}

func TestComboToggleLayerReleaseSecondKey(t *testing.T) {
	conf := &config.Config{
		Layers: []*config.Layer{
			{Name: "initial"},
			{Name: "mouse"},
		},
	}

	reloadChan := make(chan struct{}, 1)
	timeoutChan := make(chan struct{}, 1)

	exec := NewExecutor(conf, nil, nil, reloadChan, timeoutChan)

	// Simulate combo toggle layer with keys 32 (d) and 33 (f)
	exec.HandleEvent(handlers.EventBinding{
		Event: keyboard.Event{Code: 32, IsPress: true},
		Binding: config.ToggleLayerBinding{
			Layer: "mouse",
			Keys:  []uint16{32, 33},
		},
	})
	exec.HandleEvent(handlers.EventBinding{
		Event:   keyboard.Event{Code: 33, IsPress: true},
		Binding: config.NopBinding{},
	})

	if exec.CurrentLayer().Name != "mouse" {
		t.Fatalf("expected layer to be mouse, got %s", exec.CurrentLayer().Name)
	}

	// Release second key (f) first
	exec.HandleEvent(handlers.EventBinding{
		Event: keyboard.Event{Code: 33, IsPress: false},
	})

	// Should immediately return to initial layer
	if exec.CurrentLayer().Name != "initial" {
		t.Fatalf("expected layer to revert to initial after releasing second combo key, got %s", exec.CurrentLayer().Name)
	}

	// Release first key (d)
	exec.HandleEvent(handlers.EventBinding{
		Event: keyboard.Event{Code: 32, IsPress: false},
	})

	if exec.CurrentLayer().Name != "initial" {
		t.Fatalf("expected layer to remain initial after releasing first key, got %s", exec.CurrentLayer().Name)
	}
}
