# RestoreTablesNew

This API is used to restore tables to a specified point in time for MySQL DB instances.

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3.1/{{project_id}}/instances/{{instance_id}}/restore/tables`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --instance_id
    required    string    path    Instance ID
  --restore_tables.[N].database
    required    string    body    Database name
  --restore_tables.[N].tables.[N].new_name
    required    string    body    New table name
  --restore_tables.[N].tables.[N].old_name
    required    string    body    Old table name
  --restore_time
    required    integer    body    Restoration timestamp
  --is_fast_restore
    optional    boolean    body    Whether to use fast restoration. The value can be true or false.
    To set this parameter, check whether fast restoration is supported by referring to Checking Whether Fast Restoration Can Be Used for Restoring Databases or Tables (RDS for MySQL). If fast restoration is supported, but there are XA transactions in the DB instance, set this parameter to false to prevent data loss.
    If this parameter is not specified, the system determines whether to use fast restoration based on the query result of Checking Whether Fast Restoration Can Be Used for Restoring Databases or Tables (RDS for MySQL). If fast restoration is supported, but there are XA transactions in the DB instance, set this parameter to false.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS RestoreTablesNew --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS RestoreTablesNew --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "is_fast_restore": true,
    "restore_tables": [
      {
        "database": "value",
        "tables": [
          {
            "new_name": "value",
            "old_name": "value"
          }
        ]
      }
    ],
    "restore_time": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS RestoreTablesNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "04efe8e2-9255-44ae-a98b-d87cae411890"
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The DB instance name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
