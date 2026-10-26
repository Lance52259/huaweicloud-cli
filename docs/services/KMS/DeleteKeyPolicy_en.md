# DeleteKeyPolicy

This API is used to delete a key policy.

- Service: KMS (KMS)
- API Version: v2
- Request: `DELETE /v1.0/{{project_id}}/kms/key-policies/{{policy_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --policy_id
    required    string    path    **Definition**
    Key policy ID
    **Constraints**
    N/A
    **Range**
    The value must be in UUID format consisting of 36 characters.
    **Default Value**
    N/A
```

## Examples

```bash
hcloud KMS DeleteKeyPolicy --cli-profile=profileName --project_id=value --policy_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
