<!--
SPDX-FileCopyrightText: 2026 The provider-documenso authors

SPDX-License-Identifier: Apache-2.0
-->

# Decisions

## 2026-11-19

1. Kinds are Folder, Envelope, EnvelopeRecipient, EnvelopeField, EnvelopeAttachment, EnvelopeItem. The deprecated Document, Template, and DirectLink resources are excluded.
2. Envelope type is TEMPLATE only.
3. Distribute and cancel are out of scope.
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
