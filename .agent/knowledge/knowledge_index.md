# Curated Knowledge & Active Delivery Policy

Open ONLY the lane relevant to the active task, and overwrite both **Active Stage & Delivery Policy** (when workflow shifts) and the affected `<lane>.md` snapshot (< 100 lines) after consequential builds or releases.

## Active Stage & Delivery Policy
- **Current Delivery Flow:** Engine changes require `go test -v ./internal/engine`, syncing `apple/iOSApp/Shared/VuiKeyEngine.swift`, building desktop packages (`./scripts/build-release.sh`), and pushing iOS releases (`CFBundleVersion > 104`) via `.github/workflows/build-ios-appstore.yml` (`workflow_dispatch` on `main`) to **App Store TestFlight** (`RequestsOpenAccess = false` invariant).
- **Superseded Flows:** Building iOS from the separate orphan branch `origin/ios-appstore` is retired; `apple/iOSApp/` on `main` is canonical.
- **Next Horizon:** Complete App Store Review verification of `v1.0.4 (Build 104)` and prepare Google Play (`com.echipco.vuikey`) Android parity.

## Lane Routes

| Lane / Topic | When to open & update | File |
|---|---|---|
| **iOS TestFlight & App Store** | `apple/iOSApp/`, `com.echipco.vuikey`, Keyboard Extension (`RequestsOpenAccess = false`), TestFlight builds | `ios-testflight.md` |

Verify consequential claims against current source before acting.
