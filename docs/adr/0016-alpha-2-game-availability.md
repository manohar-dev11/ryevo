# ADR 0016 · Server-owned game availability

The Go registration type exposes availability. An available entry defines settings and an executable module. Coming Soon and Disabled entries provide catalog metadata only. The catalog compatibility flag is derived from the registration, and the room and match paths enforce the same registration boundary.

The standard application binary excludes imports for the three unreleased rule modules. The production browser registry excludes their view imports. The isolated loopback development fixture replaces the metadata with full registrations and enables the corresponding lazy views. No live environment variable can enable an unreleased game. A future reviewed release can change a single game by registering its module and restoring its browser loader.
