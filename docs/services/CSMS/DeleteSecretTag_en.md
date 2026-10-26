# DeleteSecretTag

This API is used to delete a secret tag.

- Service: CSMS (CSMS)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/csms/{{secret_id}}/tags/{{key}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --key
    required    string    path    Value of a tag key.
  --secret_id
    required    string    path    Secret ID
```

## Examples

```bash
hcloud CSMS DeleteSecretTag --cli-profile=profileName --project_id=value --key=value --secret_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
