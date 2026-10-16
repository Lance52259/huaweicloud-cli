# ExportTenantUpgradeStrategies

Asynchronously exports upgrade policy data.
- You can filter policies by policy name, policy type, whether to forcibly upgrade, and enabling status.
- The export task ID is returned. You can query the export result using the task ID.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/upgrade-strategies/export`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --language
    required    string    query    Language.
    - **zh_CN**: Chinese.
    - **en_US**: English.
  --is_force_upgrade
    optional    integer    query    Whether to forcibly upgrade the version. The value can be **0** (no) or **1** (yes).
  --status
    optional    integer    query    Enabling status. The value can be **0** (disabled) or **1** (enabled).
  --strategy_name
    optional    string    query    Policy name. Fuzzy match is supported.
  --strategy_priority
    optional    integer    query    Protocol policy priority.
  --strategy_type
    optional    integer    query    Policy type. The value can be **0** (server) or **1** (client).
```

## Examples

1. Run `hcloud Workspace ExportTenantUpgradeStrategies --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ExportTenantUpgradeStrategies --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "is_force_upgrade": 1,
    "language": "value",
    "status": 1,
    "strategy_name": "value",
    "strategy_priority": 1,
    "strategy_type": 1
  }
}
```

```bash
hcloud Workspace ExportTenantUpgradeStrategies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    Export task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "task-id-001"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
