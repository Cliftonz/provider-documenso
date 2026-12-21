<!--
SPDX-FileCopyrightText: 2026 The provider-documenso authors

SPDX-License-Identifier: Apache-2.0
-->

# Decisions

## 2026-11-19

1. Kinds are Folder, Envelope, EnvelopeRecipient, EnvelopeField, EnvelopeAttachment, EnvelopeItem. The deprecated Document, Template, and DirectLink resources are excluded.
2. Envelope type is TEMPLATE only. (Superseded by 30.)
3. Distribute and cancel are out of scope. (Superseded by 32.)
4. An Envelope is created with no files. EnvelopeItem references a Secret key holding PDF bytes and is create-only.
5. The Envelope spec rejects inline recipients, fields, and attachments.
6. A non-null deletedAt means the envelope no longer exists; delete always proceeds.
7. EnvelopeField supports the explicit position branch only; its type is immutable.
8. Credentials are one secret key holding JSON {"token","url"}. The provider appends /api/v2. A missing token or url is an error; there is no cloud default.
9. Naming: module path github.com/Cliftonz/provider-documenso; PROJECT_NAME provider-documenso; registries xpkg.upbound.io/cliftonz/provider-documenso and ghcr.io/cliftonz/provider-documenso; kubebuilder categories use documenso; friendly name Provider Documenso; config group documenso.m.clifton.quest (v1beta1); managed resource groups <kind>.documenso.m.clifton.quest (v1alpha1); SPDX header "SPDX-FileCopyrightText: 2026 The provider-documenso authors" and "SPDX-License-Identifier: Apache-2.0" on every source file.
10. The e2e harness runs against a self-hosted Documenso, plus a cloud saas mode.
11. Daily spec tracking follows https://app.documenso.com/api/v2/openapi.json.
12. Codegen runs via WSL on Windows dev boxes.
13. One commit per behavior on main.

## 2026-11-20

14. The spec-tracking branch is named by the UTC fetch date.

## 2026-11-21

15. Trailing slashes on the credentials url are trimmed before /api/v2 is appended.
16. The e2e harness fails on an unknown E2E_TARGET.
17. An unset Folder.parentId or Envelope.folderId means the root folder; neither is late-initialized.
18. Documented Documenso API string limits are modelled on the CRDs.
19. The Envelope spec is the core fields plus the scalar document meta and emailSettings.
20. Envelope Update always sends both auth lists; dateFormat keeps its enum.
21. EnvelopeRecipient status excludes the signing token.
22. The EnvelopeItem spec has envelopeId, fileSecretRef (create-only; the key is the filename), and optional title and order.
23. EnvelopeField fieldMeta is one flat struct; the meta type is derived from the field type.
24. EnvelopeItem.order is enforced only when set.
25. Numeric fields are float64, with CRDs generated using allowDangerousTypes.
26. CEL forbids fieldMeta on FREE_SIGNATURE and requires id and checked on RADIO and CHECKBOX values.
27. Commits use `git commit -- <paths>`. A shared hook helper snapshots atProvider for the uptest hooks.

## 2026-11-22

28. Commit trailers already on main are left as they are.
29. v0.1.0 is tagged from main with generated release notes; publishing uses the Upbound secrets.
30. Envelope.type is optional, defaults to TEMPLATE and is immutable; templateType is rejected on documents.
31. Documents are created blank, like templates; PDFs, recipients and fields come from the child kinds. /envelope/use is deferred. (Superseded by 38.)
32. Distribute is one-shot, with no cancel or redistribute; the document e2e example distributes. (Superseded by 39 and 40.)
33. EnvelopeField fieldMeta props are restricted per field type by CEL rules.
34. EnvelopeField fieldMeta late-initialization is filtered by the allowed fieldMeta table.

## 2026-12-18

35. EnvelopeField remote fieldMeta props outside the type's allow list are ignored for drift.
36. A spec fieldMeta prop the server returns absent or null is server-owned once an Update has run for the current generation, which Update (not Create) records in status.appliedGeneration; a changed spec is pushed once.
37. EnvelopeField fieldMeta values items are filtered to the per-type keys: DROPDOWN keeps value only; RADIO and CHECKBOX keep id, checked and value.

## 2026-12-19

38. Envelope.spec.template creates a DOCUMENT from a template through /envelope/use, mapping template recipients by id to email, name and signingOrder; the block cannot be added or removed; id is fixed once set; recipients are fixed from creation. (Supersedes 31.)
39. Envelope.spec.cancel cancels a PENDING document once through /envelope/cancel with the optional spec.cancelReason; outside PENDING it does nothing; cancel may be set alongside distribute; distribute acts while DRAFT and cancel while PENDING. (Supersedes 32 for cancel.)
40. Envelope.spec.redistribute is a token; each new value resends a PENDING document once to every recipient with signingStatus NOT_SIGNED through /envelope/redistribute, recorded in status.redistributed by Update; outside PENDING it does nothing; redistribute and cancel are mutually exclusive; when no recipient is NOT_SIGNED the token is recorded and nothing is sent; a token present at the initial distribute is recorded then and does not resend; a token present when a template copy is created with distribute true resends once, since Create cannot record status. (Supersedes 32 for redistribute.)

## 2026-12-21

41. Children (EnvelopeRecipient, EnvelopeField, EnvelopeAttachment) of an envelope with completedAt or deletedAt set, or whose envelope no longer exists, are released while being deleted: Observe reports them gone once the envelope is frozen or missing, so no delete is attempted, since Documenso refuses to edit a finished document.
42. EnvelopeItem follows ruling 41 using the envelope GET it already makes; while not being deleted, an item whose envelope is deleted reports an error instead of not-exists, so nothing is re-created into a dead envelope.
