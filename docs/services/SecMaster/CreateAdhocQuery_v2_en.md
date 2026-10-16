# CreateAdhocQuery

This API is used to create an ad hoc query.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `POST /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/ad-hoc-queries`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --from
    optional    integer    body    Start point.
  --query
    optional    string    body    Query details.
  --query_type
    optional    string    body    Query type.
  --script_params.[N].key
    optional    string    body    Key.
  --script_params.[N].value
    optional    string    body    Value.
  --session_id
    optional    string    body    UUID
  --source_page
    optional    string    body    Source page.
  --sql_render_from
    optional    integer    body    Start point.
  --sql_render_to
    optional    integer    body    End point.
  --time_zone
    optional    string    body    Time zone.
  --to
    optional    integer    body    End point.
```

## Examples

1. Run `hcloud SecMaster CreateAdhocQuery/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster CreateAdhocQuery/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "from": 1,
    "query": "value",
    "query_type": "value",
    "script_params": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "session_id": "value",
    "source_page": "value",
    "sql_render_from": 1,
    "sql_render_to": 1,
    "time_zone": "value",
    "to": 1
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster CreateAdhocQuery/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  operate_id
    string    Operation ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "operate_id": "208915df-7150-47d9-a6f9-4aa575efd142"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
