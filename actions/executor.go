package actions

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"time"

	"github.com/jbensmann/mouseless/config"
	"github.com/jbensmann/mouseless/handlers"
	"github.com/jbensmann/mouseless/virtual"
	log "github.com/sirupsen/logrus"
)

type Executor struct {
	config              *config.Config
	virtualKeyboard     *virtual.Keyboard
	virtualMouse        *virtual.Mouse
	reloadConfigChannel chan<- struct{}
	layerTimeoutChannel chan<- struct{}

	currentLayer *config.Layer
	// remember all keys that toggled a layer, and from which layer they came from
	toggleLayerKeys     [][]uint16
	toggleLayerPrevious []*config.Layer
	// remember all ExecPressReleaseBindings that have been executed
	execPressReleaseBindings map[uint16]config.ExecPressReleaseBinding

	keysHeld          map[uint16]bool
	lastActivityTime  time.Time
	layerTimeoutTimer *time.Timer
}

func NewExecutor(
	conf *config.Config,
	virtualKeyboard *virtual.Keyboard,
	virtualMouse *virtual.Mouse,
	reloadConfigChannel chan struct{},
	layerTimeoutChannel chan struct{},
) *Executor {
	b := Executor{
		config:                   conf,
		virtualKeyboard:          virtualKeyboard,
		virtualMouse:             virtualMouse,
		reloadConfigChannel:      reloadConfigChannel,
		layerTimeoutChannel:      layerTimeoutChannel,
		currentLayer:             conf.Layers[0],
		execPressReleaseBindings: make(map[uint16]config.ExecPressReleaseBinding),
		keysHeld:                 make(map[uint16]bool),
		lastActivityTime:         time.Now(),
	}
	return &b
}

func (b *Executor) SetNextHandler(_ handlers.EventHandler) {
}

func (b *Executor) SetLayerManager(_ handlers.LayerManager) {
}

func (b *Executor) HandleEvent(eventBinding handlers.EventBinding) {
	b.lastActivityTime = time.Now()
	if eventBinding.Event.IsPress {
		b.keysHeld[eventBinding.Event.Code] = true
		if b.layerTimeoutTimer != nil {
			b.layerTimeoutTimer.Stop()
			b.layerTimeoutTimer = nil
		}
	} else {
		delete(b.keysHeld, eventBinding.Event.Code)
		b.KeyReleased(eventBinding.Event.Code)
	}

	if eventBinding.Binding != nil {
		b.ExecuteBinding(eventBinding.Binding, eventBinding.Event.Code)
	}

	if !eventBinding.Event.IsPress && len(b.keysHeld) == 0 && b.currentLayer != b.BaseLayer() && b.currentLayer.Timeout > 0 {
		b.resetLayerTimeout()
	}
}

func (b *Executor) ExecuteBinding(binding config.Binding, causeCode uint16) {
	log.Debugf("Executing %T: %+v", binding, binding)

	switch t := binding.(type) {
	case config.MultiBinding:
		for _, binding := range t.Bindings {
			b.ExecuteBinding(binding, causeCode)
		}
	case config.SpeedBinding:
		b.virtualMouse.AddSpeedFactor(causeCode, t.Speed)
	case config.ScrollBinding:
		b.virtualMouse.ChangeScrollSpeed(causeCode, t.X, t.Y)
	case config.MoveBinding:
		b.virtualMouse.ChangeMoveSpeed(causeCode, t.X, t.Y)
	case config.ButtonBinding:
		b.virtualMouse.ButtonPress(causeCode, t.Button)
	case config.KeyBinding:
		// replace any wildcard with the key that was pressed
		keys := make([]uint16, len(t.KeyCombo))
		copy(keys, t.KeyCombo)
		for i, key := range keys {
			if key == config.WildcardKey {
				keys[i] = causeCode
			}
		}
		b.virtualKeyboard.PressKeys(causeCode, keys)
	case config.KeyPressBinding:
		b.virtualKeyboard.PressKeyManually(t.Key)
	case config.KeyReleaseBinding:
		b.virtualKeyboard.ReleaseKeyManually(t.Key)
	case config.LayerBinding:
		// deactivate any toggled layers
		if b.toggleLayerPrevious != nil {
			b.toggleLayerKeys = nil
			b.toggleLayerPrevious = nil
		}
		for _, layer := range b.config.Layers {
			if layer.Name == t.Layer {
				b.goToLayer(layer)
				break
			}
		}
	case config.ToggleLayerBinding:
		for _, layer := range b.config.Layers {
			if layer.Name == t.Layer {
				keys := t.Keys
				if len(keys) == 0 {
					keys = []uint16{causeCode}
				}
				b.toggleLayerKeys = append(b.toggleLayerKeys, keys)
				b.toggleLayerPrevious = append(b.toggleLayerPrevious, b.currentLayer)
				b.goToLayer(layer)
				break
			}
		}
	case config.ReloadConfigBinding:
		select {
		case b.reloadConfigChannel <- struct{}{}:
		default:
		}
	case config.ExecBinding:
		log.Debugf("Executing: %s", t.Command)
		executeCommandWithKey(t.Command, causeCode)
	case config.ExecPressReleaseBinding:
		log.Debugf("Executing: %s", t.PressCommand)
		executeCommandWithKey(t.PressCommand, causeCode)
		b.execPressReleaseBindings[causeCode] = t
	}
}

func (b *Executor) CurrentLayer() *config.Layer {
	return b.currentLayer
}

func (b *Executor) BaseLayer() *config.Layer {
	return b.config.Layers[0]
}

func (b *Executor) GetLayer(name string) (*config.Layer, bool) {
	for _, layer := range b.config.Layers {
		if layer.Name == name {
			return layer, true
		}
	}
	return nil, false
}

func (b *Executor) KeyReleased(code uint16) {
	// go back to the previous layer when any toggleLayerKey is released
	for i, keys := range b.toggleLayerKeys {
		matched := false
		for _, key := range keys {
			if key == code {
				matched = true
				break
			}
		}
		if matched {
			b.goToLayer(b.toggleLayerPrevious[i])
			// all layers that have been toggled after the current one are removed as well
			b.toggleLayerKeys = b.toggleLayerKeys[:i]
			b.toggleLayerPrevious = b.toggleLayerPrevious[:i]
			break
		}
	}

	// execute ExecPressReleaseBindings
	if binding, ok := b.execPressReleaseBindings[code]; ok {
		executeCommandWithKey(binding.ReleaseCommand, code)
		delete(b.execPressReleaseBindings, code)
	}

	// inform the keyboard and mouse about key releases
	if b.virtualKeyboard != nil {
		b.virtualKeyboard.OriginalKeyUp(code)
	}
	if b.virtualMouse != nil {
		b.virtualMouse.OriginalKeyUp(code)
	}
}

// goToLayer switches to the given layer and executes the appropriate exit and enter commands if set.
func (b *Executor) goToLayer(layer *config.Layer) {
	if b.currentLayer == layer {
		if b.currentLayer != b.BaseLayer() && b.currentLayer.Timeout > 0 && len(b.keysHeld) == 0 {
			b.resetLayerTimeout()
		}
		return
	}
	if b.currentLayer.ExitCommand != nil {
		executeCommand(*b.currentLayer.ExitCommand)
	}
	log.Debugf("Switching to layer %v", layer.Name)
	b.currentLayer = layer
	if layer.EnterCommand != nil {
		executeCommand(*layer.EnterCommand)
	}

	if b.layerTimeoutTimer != nil {
		b.layerTimeoutTimer.Stop()
		b.layerTimeoutTimer = nil
	}
	if b.currentLayer != b.BaseLayer() && b.currentLayer.Timeout > 0 {
		if len(b.keysHeld) == 0 {
			b.resetLayerTimeout()
		}
	}
}

func (b *Executor) resetLayerTimeout() {
	if b.layerTimeoutTimer != nil {
		b.layerTimeoutTimer.Stop()
		b.layerTimeoutTimer = nil
	}
	if b.currentLayer != b.BaseLayer() && b.currentLayer.Timeout > 0 && b.layerTimeoutChannel != nil {
		timeout := b.currentLayer.Timeout
		b.layerTimeoutTimer = time.AfterFunc(timeout, func() {
			select {
			case b.layerTimeoutChannel <- struct{}{}:
			default:
			}
		})
	}
}

func (b *Executor) OnLayerTimeout() {
	if b.currentLayer == b.BaseLayer() || b.currentLayer.Timeout <= 0 {
		return
	}
	if len(b.keysHeld) > 0 {
		return
	}
	if time.Since(b.lastActivityTime) < b.currentLayer.Timeout {
		b.resetLayerTimeout()
		return
	}
	log.Infof("Layer '%s' timed out after %v of inactivity, switching to '%s'", b.currentLayer.Name, b.currentLayer.Timeout, b.BaseLayer().Name)
	if b.toggleLayerPrevious != nil {
		b.toggleLayerKeys = nil
		b.toggleLayerPrevious = nil
	}
	b.goToLayer(b.BaseLayer())
}

func (b *Executor) Close() {
	if b.layerTimeoutTimer != nil {
		b.layerTimeoutTimer.Stop()
		b.layerTimeoutTimer = nil
	}
}

// executeCommandWithKey executes the given command with the given key as environment variable.
func executeCommandWithKey(command string, causeCode uint16) {
	alias, exists := config.GetKeyAlias(causeCode)
	if !exists {
		alias = "unknown"
	}
	executeCommand(command, fmt.Sprintf("key=%s", alias), fmt.Sprintf("key_code=%d", causeCode))
}

// executeCommand executes the given command with the given environment variables.
func executeCommand(command string, envs ...string) {
	log.Debugf("Executing command: %s", command)
	go func() {
		cmd := exec.Command("sh", "-c", command)
		cmd.Env = append(os.Environ(), envs...)
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		err := cmd.Run()
		if err != nil {
			log.Warnf("Execution of command '%s' failed: %v, stderr: %s", command, err, stderr.String())
		}
	}()
}
