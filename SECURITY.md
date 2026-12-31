# Security Policy

## Reporting

Please report suspected vulnerabilities privately through GitHub Security Advisories. Do not include secrets, private keys, real payment credentials, or personal data in a public issue.

When reporting, please include:

- A clear description of the issue and its potential impact.
- The affected version or commit (security fixes target the latest commit on `main`).
- Relevant configuration and environment details (for example, `ALLOWED_RESOURCE_HOSTS` and ledger settings), with secrets redacted.
- Minimal reproduction steps or a proof of concept where possible.

If a report requires sharing sensitive details, coordinate through the advisory thread rather than public channels.

## Trust boundaries

- A structurally valid receipt is not proof that a transaction finalized on-chain. Receipt validation checks structure and policy; on-chain finalization must be verified independently through a trusted source.
- Configure `ALLOWED_RESOURCE_HOSTS` in production; the empty default is intended for local evaluation only and accepts any resource host.
- Place the service behind authenticated infrastructure if audit history contains sensitive resource URLs, since audit records may retain those URLs.
- Back up and protect the ledger volume. It is part of the replay-defense boundary; losing or tampering with ledger state can weaken replay protection.
- Terminate TLS at a trusted reverse proxy and restrict direct access to the application port so clients cannot bypass transport protections.

## Supported versions

Security fixes are applied to the latest commit on `main`.
