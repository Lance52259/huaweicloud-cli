# ChangeSqlSwitch

This API is used to enable or disable SQL Explorer. After this function is enabled, the instance performance loss is within 5%. Enabling SQL Explorer will allow DAS to store all SQL statement logs for analysis. You can set the retention period of SQL explorer data. After the retention period expires, the data is automatically deleted. If not specified, the data is retained for seven days.
This API is used to enable or disable Slow Query Log. After this function is enabled, DAS stores slow query logs for analysis. You can set the retention period of slow query logs. After the retention period expires, the data is automatically deleted. If not specified, the data is retained for seven days. Only paid instances are supported.

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/sql/switch`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type
  --instance_id
    required    string    path    Instance ID
  --datastore_type
    required    string    body    Database type. **DAS SQL Explorer** is available to MySQL and GaussDB(for MySQL). **DAS Slow Query Log** is available to MySQL, GaussDB(for MySQL), and PostgreSQL.
  --status
    required    integer    body    Switch status. The value can be **0** (disabled) or **1** (enabled).
  --type
    required    string    body    Type of the toggle The options are **DAS SQL Explorer** and **DAS Slow Query Log**, indicating that DAS collects all SQL statements executed and slow query logs, respectively.
  --retention_days
    optional    integer    body    SQL data retention period (day) Collected SQL data can be stored for seven days by default and 30 days at most. It will be automatically deleted after this retention period expires. If you want to retain the data for more than 30 days, perform operations on the DAS console.
```

## Examples

1. Run `hcloud DAS ChangeSqlSwitch --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ChangeSqlSwitch --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "datastore_type": "value",
    "retention_days": 1,
    "status": 1,
    "type": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS ChangeSqlSwitch --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Switch status. The value can be **Enabled**, **Disabled**, or **Switching**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "status": "Enabled"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
