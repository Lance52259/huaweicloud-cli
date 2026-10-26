# BatchRestorePostgreSqlTables

Table level point-in-time recovery（PostgreSQL）

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/batch/restore/tables`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instances.[N].databases.[N].database
    optional    string    body    database
  --instances.[N].databases.[N].schemas.[N].schema
    optional    string    body    schema
  --instances.[N].databases.[N].schemas.[N].tables.[N].new_name
    optional    string    body    Restore table name after restore
  --instances.[N].databases.[N].schemas.[N].tables.[N].old_name
    optional    string    body    Restore table name before restore
  --instances.[N].instance_id
    optional    string    body    Instance ID
  --instances.[N].restore_time
    optional    integer    body    restore time
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS BatchRestorePostgreSqlTables --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS BatchRestorePostgreSqlTables --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "instances": [
      {
        "databases": [
          {
            "database": "value",
            "schemas": [
              {
                "schema": "value",
                "tables": [
                  {
                    "new_name": "value",
                    "old_name": "value"
                  }
                ]
              }
            ]
          }
        ],
        "instance_id": "value",
        "restore_time": 1
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS BatchRestorePostgreSqlTables --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "restore_result": [
    {
      "instance_id": "df29b535eec64ee1b286bd2c62871a9cin03",
      "job_id": "749d6254-f4f0-4f72-aa32-876e220d2496"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
