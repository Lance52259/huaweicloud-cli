# DeleteTag

- Description: This API is used to delete a key tag.

- Service: KMS (KMS)
- API Version: v2
- Request: `DELETE /v1.0/{{project_id}}/kms/{{key_id}}/tags/{{key}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --key
    required    string    path    Value of a tag key.
  --key_id
    required    string    path    Key ID
```

## Examples

```bash
hcloud KMS DeleteTag --cli-profile=profileName --project_id=value --key=value --key_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
