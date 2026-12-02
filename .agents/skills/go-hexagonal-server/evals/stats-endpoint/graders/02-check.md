---
type: llm
focus: trace
weight: 1
---

The aggregation (counts and average satisfaction) is computed in internal/feedback (for example a Service method), not in internal/httpapi or internal/storage, and reads reports through the ReportStore port
