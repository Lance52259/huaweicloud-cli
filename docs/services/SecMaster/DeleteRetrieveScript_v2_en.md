# DeleteRetrieveScript

This API is used to delete a retrieval script.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/retrieve-scripts/{{retrieve_script_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --retrieve_script_id
    required    string    path    Retrieval script ID.
  --workspace_id
    required    string    path    Workspace ID.
```

## Examples

```bash
hcloud SecMaster DeleteRetrieveScript/v2 --cli-profile=profileName --project_id=value --retrieve_script_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  script_id
    string    UUID
  delete_time
    integer    Timestamp, in ms.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "delete_time": 0,
  "script_id": "00000000-0000-0000-0000-000000000000"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
