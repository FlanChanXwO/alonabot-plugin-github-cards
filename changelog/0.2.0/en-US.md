# 0.2.0

## Changed

- Target AlonaBot Core and SDK v0.6.0 (component protocol 2). CI and release packaging use the same pinned SDK.
- Separate subscription filters from delivery and storage without changing command syntax or webhook authentication.
- Migrate known OneBot11 and QQ conversation IDs while preserving settings, cursors, deduplication and pending deliveries. Keep unknown legacy targets paused; see the upgrade guide before upgrading an existing installation.
