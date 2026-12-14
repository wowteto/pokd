# POKD 3.0 Migration Plan

Version: 3.0-draft. Principle: additive changes only; no existing functionality
is deleted or re-interpreted.

## 1. Compatibility findings (audit)

- PER wire format `per/1`: adding `omitempty` v2 fields keeps encodings of
  existing definitions byte-identical (CBOR maps omit empty fields) — verified
  by hash-stability unit tests.
- Rights records: new fields (`suspended_from`, delegations) are additive;
  genesis import treats missing fields as zero values.
- Economics: badges/reputation/eligibility are new stores; existing records
  unchanged.
- Nodecapital revenue: new `tax_amount` field defaults to 0, which reproduces
  the previous distributable formula exactly.
- Proto: new messages/queries are additive; field numbers of existing messages
  are unchanged.

## 2. Migration steps

1. Deploy libraries (per v2 optional fields) — no chain state migration needed.
2. Upgrade chain binary via coordinated upgrade (height-gated): new modules'
   genesis defaults initialize empty stores; existing balances/records untouched.
3. Clients upgrade to emit `schema_version: "2.0"` + classification when ready;
   old clients keep working (fields optional).
4. PER-M activation (future): separate coordinated change flipping the transfer
   gate only after legal review (M8); until then the gate returns unsupported.

## 3. Risks

| Risk | Mitigation |
| --- | --- |
| Definition hash drift from new fields | omitempty + stability tests |
| Genesis import of old exports | zero-value defaults; genesis round-trip tests |
| Module ordering/pruning state issues | Full localnet regression per release (see audit B-02 lesson: live tx smoke test mandatory) |
| Legal misclassification by issuers | Classification is metadata; regulated profile + legal gates enforced in code paths that exist |

## 4. Rollback

Additive stores are ignored by older binaries; coordinated downgrade requires
halting at upgrade height and restarting the previous binary (records written
by new messages would be invisible to old code — snapshot before upgrade).
