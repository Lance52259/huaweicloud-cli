# ListServerHdaDetails

Queries HDA information of a server.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/app-servers/access-agent/list`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of records to be queried. The value ranges from 1 to 100. The default value is **10**.
  --offset
    optional    integer    query    Query offset. The default value is **0**.
  --server_group_id
    optional    string    query    Server group ID.
  --server_name
    optional    string    query    Server.
```

## Examples

1. Run `hcloud WorkspaceApp ListServerHdaDetails --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp ListServerHdaDetails --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "server_group_id": "value",
    "server_name": "value"
  }
}
```

```bash
hcloud WorkspaceApp ListServerHdaDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total
  items.[N].server_id
    string    Server ID.
  items.[N].machine_name
    string    Server Name.
  items.[N].maintain_status
    boolean    Server maintenance status.
    - **true**: in maintenance
    - **false**: not in maintenance
  items.[N].server_name
    string    Server.
  items.[N].server_group_id
    string    Specifies the server group ID.
  items.[N].server_group_name
    string    ECS group name.
  items.[N].sid
    string    SID of the server.
  items.[N].session_count
    integer    Sessions.
  items.[N].status
    string    Instance statuses
    * `UNREGISTER` - Not ready
    * `REGISTERED` - Ready state
    * `MAINTAINING`: being maintained
    * `FREEZE` - Frozen
    * `STOPPED` - Stop
    * `NONE` - Abnormal status.
  items.[N].current_version
    string    Current AccessAgent Version.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 0,
  "items": [
    {
      "current_version": "22.10.0.1020",
      "machine_name": "APS-DDP9KKUYTR",
      "maintain_status": true,
      "server_group_id": "489533790436196976",
      "server_group_name": "Server Group Used in the Test",
      "server_id": "489533790436196976",
      "server_name": "APS-20221011032502-DL51DUK113",
      "session_count": 10,
      "sid": "489533790436196976",
      "status": "UNREGISTER"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
