---
paths:
  - "api/**"
  - "config/crd/**"
---

# API types

- After any change, run `mise run manifests && mise run generate` and commit the output. A stale
  apply configuration drops the new field from every status write (`TestStatusApplyConfigurationCoversAllFields`).
- Give every new field validation markers: length, item count, and a range, pattern or enum where one fits.
- Mark each field `+required` or `+optional`. Make an optional number a pointer when zero means something
  different from unset.
- Use `metav1.Condition` for state and `metav1.Time` for times.
- A new per-feed status field goes on `FeedStatus`. `FeedStatus.LastSent` must stay an atomic map, or
  pruned keys never disappear.
- Update `docs/schema.md` and the README tables when a user-facing field changes.
