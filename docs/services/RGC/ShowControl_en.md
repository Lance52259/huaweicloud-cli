# ShowControl

This API is used to query details about a preset governance policy.

- Service: RGC (RGC)
- API Version: v1
- Request: `GET /v1/governance/controls/{{control_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --control_id
    required    string    path    Governance policy ID.
```

## Examples

```bash
hcloud RGC ShowControl --cli-profile=profileName --control_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  identifier
    string    Governance policy ID.
  implementation
    string    Policy type.
  guidance
    string    Implementation recommendation.
  resource.[N]
    array<string>    Governed resources.
  service
    string    Service the governance policy applies to.
  behavior
    string    Type of a governance policy. A governance policy can be preventive, detective, or proactive.
  control_objective
    string    Pre-defined objective that the governance policy helps you enforce.
  framework.[N]
    array<string>    Industry-standard compliance framework that the governance policy helps to enforce.
  artifacts.[N].content.en
    string    Policy content in English.
  artifacts.[N].content.ch
    string    Policy content in Chinese.
  artifacts.[N].type
    string    Type of a governance policy.
  aliases.[N]
    array<string>    Alias of a governance policy.
  owner
    string    Source of a governance policy.
  severity
    string    Relative risk associated with any violation of the governance policy.
  version
    string    Version of a governance policy.
  release_date
    string    Time when a governance policy is released.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "aliases": [
    "string"
  ],
  "artifacts": [
    {
      "content": {
        "ch": "string",
        "en": "string"
      },
      "type": "string"
    }
  ],
  "behavior": "string",
  "control_objective": "string",
  "framework": [
    "string"
  ],
  "guidance": "string",
  "identifier": "string",
  "implementation": "string",
  "owner": "string",
  "release_date": "2023-11-21T06:55:57.419Z",
  "resource": [
    "string"
  ],
  "service": "string",
  "severity": "string",
  "version": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
