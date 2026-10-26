# ListTenantUpgradeStrategies

Lists upgrade policies by page.
- You can query policies by policy name (fuzzy or exact match), policy type, whether to forcibly upgrade, enabling status, and priority.
- By default, the policies are sorted in ascending order of priority.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/upgrade-strategies`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --is_accurate_name
    optional    boolean    query    Whether to exactly match the name.
  --is_force_upgrade
    optional    integer    query    Whether to forcibly upgrade the version. The value can be **0** (no) or **1** (yes).
  --limit
    optional    integer    query    Number of records on each page. The default value is **10**, and the maximum value is **100**.
  --offset
    optional    integer    query    Offset. The default value is **0**.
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

Run `hcloud Workspace ListTenantUpgradeStrategies --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListTenantUpgradeStrategies --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "is_accurate_name": true,
    "is_force_upgrade": 1,
    "limit": 1,
    "offset": 1,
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
hcloud Workspace ListTenantUpgradeStrategies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total quantity.
  strategies.[N].id
    string    Policy ID.
  strategies.[N].project_id
    string    Project ID.
  strategies.[N].strategy_type
    integer    Policy type. The value can be **0** (server) or **1** (client).
  strategies.[N].strategy_name
    string    Policy name.
  strategies.[N].is_force_upgrade
    integer    Whether to forcibly upgrade the version. The value can be **0** (no) or **1** (yes).
  strategies.[N].min_version
    string    Upgrade is required if the version is earlier than this version.
  strategies.[N].target_version
    string    Target version.
  strategies.[N].strategy_desc
    string    Policy description.
  strategies.[N].strategy_priority
    integer    Priority. A smaller value indicates a higher priority.
  strategies.[N].status
    integer    Status. The value can be **0** (disabled) or **1** (enabled).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "strategies": [
    {
      "id": "strategy-001",
      "is_force_upgrade": 1,
      "min_version": "1.0.0",
      "project_id": "project-001",
      "status": 1,
      "strategy_desc": "Upgrade to the latest version.",
      "strategy_name": "vGPU policy.",
      "strategy_priority": 1,
      "strategy_type": 0,
      "target_version": "2.0.0"
    }
  ],
  "total_count": 100
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
