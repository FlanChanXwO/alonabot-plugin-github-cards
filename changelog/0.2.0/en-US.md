# 0.2.0

## Added

- Localize the plugin description, command menu descriptions, configuration hints, and link preview toggle status in English and Simplified Chinese.

## Changed

- Target AlonaBot Core and SDK v0.6.0 (component protocol 2). CI and release packaging use the same pinned SDK.
- Separate GitHub API, configuration, storage, handlers and domain helpers. Use direct argument binding for ordinary commands without changing documented syntax or webhook authentication.
- Migrate known OneBot11 and QQ conversation IDs while preserving settings, cursors, deduplication and pending deliveries. Keep unknown legacy targets paused; see the upgrade guide before upgrading an existing installation.
