# ShowSqlSwitchStatus

This API is used to query whether SQL Explorer and Slow Query Log are enabled. Only paid instances are supported.

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/sql/switch`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type
  --instance_id
    required    string    path    Instance ID
  --datastore_type
    required    string    query    Database type. **DAS SQL Explorer** is available to MySQL and GaussDB(for MySQL).  **DAS Slow Query Log** is available to MySQL, GaussDB(for MySQL), and PostgreSQL.
  --type
    required    string    query    Type of the toggle. The options are **DAS SQL Explorer** and **DAS Slow Query Log**, indicating that DAS collects all SQL statements executed and slow query logs, respectively.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ShowSqlSwitchStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ShowSqlSwitchStatus --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "datastore_type": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ShowSqlSwitchStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Switch status. The value can be **Enabled**, **Disabled**, or **Switching**.
  retention_days
    integer    SQL data retention period (day)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "retention_days": 7,
  "status": "Enabled"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
