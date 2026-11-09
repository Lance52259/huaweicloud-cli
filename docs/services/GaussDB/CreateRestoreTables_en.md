# CreateRestoreTables

This API is used to restore tables to a specified point in time.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/backups/restore/tables`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type. The default value is **en-us**.
    **Range**
    - en-us
    - zh-cn
  --instance_id
    required    string    path    Instance ID, which is compliant with the UUID format.
  --restore_tables.[N].database
    required    string    body    Database name.
  --restore_tables.[N].tables.[N].new_name
    required    string    body    Table name after the restoration.
  --restore_tables.[N].tables.[N].old_name
    required    string    body    Table name before the restoration.
  --restore_time
    required    string    body    Backup time, in timestamp format.
  --last_table_info
    optional    string    body    Whether data is restored to the most recent table. Default value: **false**
    - **true**: most recent table
    - **false**: time-specific table
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB CreateRestoreTables --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB CreateRestoreTables --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "last_table_info": "string",
    "restore_tables": [
      {
        "database": "string",
        "tables": [
          {
            "new_name": "string",
            "old_name": "string"
          }
        ]
      }
    ],
    "restore_time": "string"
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
hcloud GaussDB CreateRestoreTables --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "9c77973c-9332-4fbe-bb4d-b76760dbc9b2"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
