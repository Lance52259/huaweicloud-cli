# ExportTenantUpgradeStrategies

Asynchronously exports upgrade policy data.
- You can filter policies by policy name, policy type, whether to forcibly upgrade, and enabling status.
- The export task ID is returned. You can query the export result using the task ID.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/upgrade-strategies/export`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ExportTenantUpgradeStrategies --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ExportTenantUpgradeStrategies --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ExportTenantUpgradeStrategies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
