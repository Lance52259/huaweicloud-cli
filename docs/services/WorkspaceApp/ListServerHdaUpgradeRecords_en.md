# ListServerHdaUpgradeRecords

Queries HDA upgrade tracing records of a server.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/app-servers/access-agent/upgrade-record`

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
```

## Examples

```bash
hcloud WorkspaceApp ListServerHdaUpgradeRecords --cli-profile=profileName --project_id=value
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
  items.[N].server_name
    string    Server.
  items.[N].server_group_name
    string    ECS group name.
  items.[N].sid
    string    SID of the server.
  items.[N].current_version
    string    Current AccessAgent Version.
  items.[N].target_version
    string    Target AccessAgent Version.
  items.[N].upgrade_status
    string    HDA upgrade status.
    - **fail**: The upgrade failed.
    - **upgrade success**: The upgrade succeeded.
  items.[N].upgrade_time
    string    Update time.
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
      "server_group_name": "Server Group Used in the Test",
      "server_id": "489533790436196976",
      "server_name": "APS-20221011032502-DL51DUK113",
      "sid": "489533790436196976",
      "target_version": "22.10.0.1022",
      "upgrade_status": "SUCCESS",
      "upgrade_time": "2022-10-25 10:25:10"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
