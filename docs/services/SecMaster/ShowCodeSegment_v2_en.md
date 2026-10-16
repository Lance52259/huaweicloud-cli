# ShowCodeSegment

This API is used to view code snippets.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `GET /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/code-segments/{{code_segment_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --code_segment_id
    required    string    path    Code snippet ID.
  --workspace_id
    required    string    path    Workspace ID.
```

## Examples

```bash
hcloud SecMaster ShowCodeSegment/v2 --cli-profile=profileName --project_id=value --code_segment_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  code_segment_id
    string    UUID
  project_id
    string    Project ID.
  workspace_id
    string    Workspace ID.
  code_segment_name
    string    Code snippet name.
  description
    string    Code snippet description.
  code
    string    Code snippet.
  create_by
    string    IAM user ID.
  create_time
    integer    Timestamp, in ms.
  update_by
    string    IAM user ID.
  update_time
    integer    Timestamp, in ms.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "limit 1",
  "code_segment_id": "ff724887-bfc6-4aef-bca4-d1034a7874b8",
  "code_segment_name": "test ",
  "create_by": "test_user",
  "create_time": 1768384489051,
  "description": "",
  "project_id": "c796dfc5f1644915ae072b7642a2cd93",
  "update_by": "test_user",
  "update_time": 1768384489051,
  "workspace_id": "5317af6c-aea0-4bd2-bd6b-08de5fd3b155"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
