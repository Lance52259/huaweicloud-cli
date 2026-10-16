# UpdateCodeSegment

This API is used to update a code snippet.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/code-segments/{{code_segment_id}}`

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
  --code
    optional    string    body    Code snippet.
  --code_segment_name
    optional    string    body    Code snippet name.
  --description
    optional    string    body    Code snippet description.
```

## Examples

1. Run `hcloud SecMaster UpdateCodeSegment/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster UpdateCodeSegment/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "code": "value",
    "code_segment_name": "value",
    "description": "value"
  },
  "path": {
    "code_segment_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster UpdateCodeSegment/v2 --cli-profile=profileName --cli-jsonInput=request.json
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
