# Graph Report - mouseless  (2026-12-19)

## Corpus Check
- cluster-only mode — file stats not available

## Summary
- 382 nodes · 813 edges · 18 communities (13 shown, 5 thin omitted)
- Extraction: 86% EXTRACTED · 14% INFERRED · 0% AMBIGUOUS · INFERRED: 114 edges (avg confidence: 0.83)
- Token cost: 22,641 input · 221 output

## Graph Freshness
- Built from commit: `195ac515`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- Mouse Action Execution
- Layer Management Handlers
- Input Device Reading
- Config Binding Parsing
- Executor and Dependencies
- Main Entry and Config Loading
- Combo and Tap-Hold Handling
- Example Key Bindings
- Minimal Config Example
- Release Workflow
- Combo and Layer Tests
- GoReleaser Build Config
- Full Config Example
- Lint Workflow
- Build Script
- Golangci Lint Config
- Install Script
- Module Root

## God Nodes (most connected - your core abstractions)
1. `Config` - 59 edges
2. `Executor` - 43 edges
3. `Mouse` - 28 edges
4. `bindings` - 26 edges
5. `EventBinding` - 18 edges
6. `Device` - 18 edges
7. `BaseBinding` - 18 edges
8. `TapHoldHandler` - 17 edges
9. `Layer` - 17 edges
10. `bindings` - 17 edges

## Surprising Connections (you probably didn't know these)
- `Executor` --references--> `ExecPressReleaseBinding`  [EXTRACTED]
  actions/executor.go → config/config.go
- `Executor` --references--> `Config`  [EXTRACTED]
  actions/executor.go → config/config.go
- `NewExecutor()` --references--> `Config`  [EXTRACTED]
  actions/executor.go → config/config.go
- `NewEventHandlerMock()` --references--> `Config`  [EXTRACTED]
  handlers/helpers_test.go → config/config.go
- `testCase()` --references--> `Config`  [EXTRACTED]
  handlers/helpers_test.go → config/config.go

## Import Cycles
- None detected.

## Communities (18 total, 5 thin omitted)

### Community 0 - "Mouse Action Execution"
Cohesion: 0.08
Nodes (12): executeCommand(), executeCommandWithKey(), GetKeyAlias(), MouseButton, convertEventToString(), Keyboard, Mouse, Vector (+4 more)

### Community 1 - "Layer Management Handlers"
Cohesion: 0.09
Nodes (17): GetKeyCode(), Layer, ModLayerBinding, BaseHandler, NewDefaultHandler(), DefaultHandler, EventHandler, EventHandlerMock (+9 more)

### Community 2 - "Input Device Reading"
Cohesion: 0.09
Nodes (10): Device, DeviceState, Event, NewKeyboardDevice(), ev(), syn(), TestHandlePointerEvent(), PointerForwarder (+2 more)

### Community 3 - "Config Binding Parsing"
Cohesion: 0.12
Nodes (24): Action, BaseBinding, ButtonBinding, Config, parseBinding(), parseKey(), parseKeyCombo(), parseLayer() (+16 more)

### Community 5 - "Main Entry and Config Loading"
Cohesion: 0.15
Nodes (16): ReadConfig(), addDevice(), deviceCreated(), deviceMatches(), deviceRemoved(), exitError(), initHandlers(), isKeyboardDevice() (+8 more)

### Community 6 - "Combo and Tap-Hold Handling"
Cohesion: 0.17
Nodes (9): Binding, IsModifierKey(), TapHoldBinding, attachComboKeys(), ComboHandler, ComboState, EventBinding, TapHoldHandler (+1 more)

### Community 7 - "Example Key Bindings"
Cohesion: 0.08
Nodes (26): a, capslock, d, e, esc, f, f+d, h (+18 more)

### Community 8 - "Minimal Config Example"
Cohesion: 0.09
Nodes (22): baseMouseSpeed, baseScrollSpeed, a, capslock, d, e, f, i (+14 more)

### Community 9 - "Release Workflow"
Cohesion: 0.09
Nodes (22): permissions, runs-on, steps, GITHUB_TOKEN, jobs, build, name, on (+14 more)

### Community 10 - "Combo and Layer Tests"
Cohesion: 0.20
Nodes (19): NewExecutor(), TestComboToggleLayerReleaseFirstKey(), TestComboToggleLayerReleaseSecondKey(), TestLayerTimeout(), TestLayerTimeoutHeldKey(), TestLayerTimeoutResetOnActivity(), ParseConfig(), TestParseLayerTimeout() (+11 more)

### Community 11 - "GoReleaser Build Config"
Cohesion: 0.09
Nodes (21): archives, files, formats, name_template, wrap_in_directory, before, hooks, builds (+13 more)

### Community 12 - "Full Config Example"
Cohesion: 0.11
Nodes (17): baseMouseSpeed, baseScrollSpeed, comboTime, devices, devicesExclude, layers, enterCommand, exitCommand (+9 more)

### Community 13 - "Lint Workflow"
Cohesion: 0.13
Nodes (14): runs-on, steps, jobs, golangci, name, on, pull_request, push (+6 more)

## Knowledge Gaps
- **1 isolated node(s):** `github.com/jbensmann/mouseless`
  These have ≤1 connection - possible missing edges. (Counts symbols only; 124 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **5 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Config` connect `Config Binding Parsing` to `Mouse Action Execution`, `Layer Management Handlers`, `Executor and Dependencies`, `Main Entry and Config Loading`, `Combo and Tap-Hold Handling`, `Combo and Layer Tests`?**
  _High betweenness centrality (0.106) - this node is a cross-community bridge._
- **What connects `github.com/jbensmann/mouseless` to the rest of the system?**
  _1 weakly-connected nodes found - possible missing edges._
- **Should `Mouse Action Execution` be split into smaller, more focused modules?**
  _Cohesion score 0.0824524312896406 - nodes in this community are weakly interconnected._
- **Why does `Executor` connect `Executor and Dependencies` to `Mouse Action Execution`, `Layer Management Handlers`, `Input Device Reading`, `Config Binding Parsing`, `Main Entry and Config Loading`, `Combo and Tap-Hold Handling`, `Combo and Layer Tests`?**
  _High betweenness centrality (0.070) - this node is a cross-community bridge._
- **Should `Layer Management Handlers` be split into smaller, more focused modules?**
  _Cohesion score 0.09388335704125178 - nodes in this community are weakly interconnected._
- **Why does `Mouse` connect `Mouse Action Execution` to `Input Device Reading`, `Executor and Dependencies`, `Main Entry and Config Loading`, `Combo and Tap-Hold Handling`, `Combo and Layer Tests`?**
  _High betweenness centrality (0.058) - this node is a cross-community bridge._
- **Should `Input Device Reading` be split into smaller, more focused modules?**
  _Cohesion score 0.09247311827956989 - nodes in this community are weakly interconnected._