# DeleteV2Compute

Delete Compute, by entering compute resource ID, returns operation result. This API is asynchronous. Can be obtained through List Compute Versions API to get operation results, see List Compute Versions。

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `DELETE /v2/workspaces/{{workspace_id}}/computes/{{compute_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --compute_id
    required    string    path    **Parameter Description**: Compute resource ID.
    **Constraints**: N/A.
    **Value Range**: Length is 36 characters, combination of English letters, numbers and hyphens.
    **Default Value**: N/A.
  --workspace_id
    required    string    path    **Parameter Description**: Workspace ID. 
    **Constraints**: N/A. 
    **Value Range**: Length is 32-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
```

## Examples

```bash
hcloud AIDataLake DeleteV2Compute --cli-profile=profileName --compute_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
