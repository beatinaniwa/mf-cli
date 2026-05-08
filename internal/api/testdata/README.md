# Invoice API testdata

This directory holds JSON fixtures used by the invoice API and command
tests. Fixtures are pinned to the committed `iv_openapi.yaml` (see repo
root for provenance) and are not updated automatically when the live
API changes.

## Provenance

| File                          | Source                                                      |
| ----------------------------- | ----------------------------------------------------------- |
| `billings_list.json`          | derived from `paths./billings.get.responses.200` example    |
| `billing_get.json`            | derived from spec example, schema-required fields filled in |
| `create_billing_request.json` | derived from `requestBodies.BillingNewTemplateCreateRequest`|
| `partner_get.json`            | example value of `components.examples.Partner`              |
| `department_get.json`         | example value of `components.examples.Department`           |
| `item_get.json`               | example value within the items list response                |

If the spec is refreshed, regenerate the affected fixtures and update
this manifest.
