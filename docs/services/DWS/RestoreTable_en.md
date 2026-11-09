# RestoreTable

This API is used to restore a table.

- Service: DWS (DWS)
- API Version: v2
- Request: `POST /v1/{{project_id}}/snapshots/{{snapshot_id}}/table-restore`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --snapshot_id
    required    string    path    Snapshot ID
  --case_sensitive
    required    boolean    body    Indicates whether the name is case sensitive.
  --database
    required    string    body    Database name
  --restore_table_list.[N].schema_name
    required    string    body    Schema name
  --restore_table_list.[N].table_name
    required    string    body    Table name
  --target_table_list.[N].schema_name
    required    string    body    Schema name
  --target_table_list.[N].table_name
    required    string    body    Table name
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DWS RestoreTable --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DWS RestoreTable --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "case_sensitive": true,
    "database": "string",
    "restore_table_list": [
      {
        "schema_name": "string",
        "table_name": "string"
      }
    ],
    "target_table_list": [
      {
        "schema_name": "string",
        "table_name": "string"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "snapshot_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DWS RestoreTable --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Job ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "2c9081c0894918c301894e503ef21b68"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
