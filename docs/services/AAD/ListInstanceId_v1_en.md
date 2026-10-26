# ListInstanceId

Querying Domain's Instance Ids

- Service: AAD (AAD)
- API Version: v1
- Request: `GET /v1/aad/protected-domains/{{domain_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    domain id
```

## Examples

```bash
hcloud AAD ListInstanceId/v1 --cli-profile=profileName --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instance_ids.[N]
    array<string>    the id list of instances
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance_ids": [
    "c81cXXXX-XXXX-XXXX-XXXX-XXXXb984"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
