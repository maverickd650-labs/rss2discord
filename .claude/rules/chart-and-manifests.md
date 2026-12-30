---
paths:
  - "dist/**"
  - "config/**"
  - "test/chart/**"
  - "test/promrules/**"
---

# Helm chart and manifests

- Refresh the chart with `mise run helm-chart-refresh`. Never run `kubebuilder edit` for it by hand, and
  never pass `--force`, which rebuilds `values.yaml` and `_helpers.tpl` without this project's changes.
- The refresh keeps these hand-tuned templates: `manager/manager.yaml`,
  `metrics/controller-manager-metrics-service.yaml`, `prometheus/controller-manager-metrics-monitor.yaml`,
  `rbac/manager-role.yaml` and `rbac/manager-rolebinding.yaml`. It prints what kubebuilder would have
  changed in them; review that after a kubebuilder upgrade.
- `prometheus/grafana-dashboard.yaml`, `prometheus/prometheus-rule.yaml` and `dashboards/*.json` are ours
  alone. Edit them directly.
- `manager-role.yaml` is not refreshed. After changing a `+kubebuilder:rbac` marker, copy the new rules from
  `config/rbac/role.yaml` (`TestChartManagerRoleRulesMatchConfig`).
- After a template change, run `go test ./test/chart -update` with the mise-pinned Helm on `PATH`, and
  review the golden diff.
- Outcome regexes in the dashboard and alerts must match the controller's labels exactly. Prometheus
  anchors them at both ends.
- Keep RBAC least-privilege: no wildcards.
- Keep the manager's `securityContext`: `runAsNonRoot`, `readOnlyRootFilesystem`, no privilege
  escalation, all capabilities dropped, `RuntimeDefault` seccomp.
