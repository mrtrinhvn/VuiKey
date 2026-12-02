---
title: VuiKey iOS TestFlight & App Store Lane Snapshot
scope: apple/iOSApp, apple/VuiKeyKit, .github/workflows/build-ios-appstore.yml
status: active
verified: 2026-12-03
sources:
  - apple/iOSApp/project.yml
  - apple/iOSApp/AppInfo.plist
  - apple/iOSApp/KeyboardInfo.plist
  - apple/iOSApp/Shared/VuiKeyEngine.swift
  - .github/workflows/build-ios-appstore.yml
supersedes: null
---

# VuiKey iOS TestFlight & App Store Lane (`ios-testflight`)

## Current State Snapshot
- **Bundle IDs:** `com.echipco.vuikey` (Container App) + `com.echipco.vuikey.keyboard` (Custom Keyboard Extension), Team ID `4Z5QMNAN23`.
- **Live TestFlight Version:** `1.0.3` (`CFBundleVersion = 103`), uploaded via GitHub Actions (`macos-26-intel` + `xcodegen`).
- **Canonical Source Location:** `apple/iOSApp/` on `main` (previously uploaded from orphan branch `origin/ios-appstore` commit `3ad9aac`; verified 100% byte-identical to `apple/iOSApp/` and `apple/VuiKeyKit/Sources/VuiKeyEngine/VuiKeyEngine.swift`).
- **Security & Privacy Invariant:** `RequestsOpenAccess = false` in `KeyboardInfo.plist` — 100% offline, zero network/analytics/AdMob inside the keyboard extension.
- **Engine Sync Rule:** Whenever `internal/engine/` or `apple/VuiKeyKit/Sources/VuiKeyEngine/VuiKeyEngine.swift` changes, keep `apple/iOSApp/Shared/VuiKeyEngine.swift` byte-synchronized before bumping `CFBundleVersion` (`104+`).

## Recent Changes (Max 5)
- **2026-12-03:** Verified 100% byte parity between TestFlight Build `103` (`origin/ios-appstore` @ `3ad9aac`) and `apple/iOSApp/`; unified `.github/workflows/build-ios-appstore.yml` directly onto `main`.
