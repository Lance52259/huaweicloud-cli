# PutGlobalPrivacyNew

set global privacy

- Service: DAS (DAS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/policy/{{agree_status}}/put-global-privacy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --agree_status
    required    integer    path    agreement status (1: agreed)
```

## Examples

```bash
hcloud DAS PutGlobalPrivacyNew --cli-profile=profileName --project_id=value --agree_status=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  policy
    boolean    whether agreed
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "policy": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
