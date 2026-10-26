# CheckSnapshot

Check snapshot information. The validation succeeds when the status code is 200.

- Service: DWS (DWS)
- API Version: v2
- Request: `POST /v1/{{project_id}}/snapshots/check`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --snapshot_name
    optional    string    body    **Parameter Description**:
    Snapshot name.
    **Constraints**:
    N/A.
    **Value Range**:
    Not empty. String.
    **Default Value**:
    N/A.
```

## Examples

```bash
hcloud DWS CheckSnapshot --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    object    Empty response for successful requests.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
