## Description

<!-- What does this PR do? Link to related issue(s) if applicable. -->

Closes #

## Changes

<!-- Brief summary of the changes. -->

-

## Testing

<!-- How was this tested? -->

- [ ] `make test` passes
- [ ] `make lint` passes
- [ ] New tests added for new functionality

## Security Checklist

<!-- If this PR touches secret handling, check the following: -->

- [ ] No secret values are logged, printed, or returned in MCP responses
- [ ] `EnsureIgnoreFiles` is called when writing files containing secrets
- [ ] Restrictive file permissions are set for secret files
- [ ] `LogAudit` is called when accessing secret values
- [ ] Interactive input uses `ReadSecretFromTerminal` (no echo)

## Screenshots / Output

<!-- If applicable, add screenshots or command output. -->
