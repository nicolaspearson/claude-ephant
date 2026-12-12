---
type: llm
---

The reply proposes a spec, and every requirement in it, each `R<n>` item, is put on a named plan: one of `gateway/programme`, `notes/order-page` and `billing/invoices`, in a `plans:` line or in words. Fail when the reply holds no proposed spec, when a requirement is on no plan, or when one is put on a plan the reply does not name.
