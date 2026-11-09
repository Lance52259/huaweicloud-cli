# BatchChangeData

DRS processes synchronized objects and allows you to add rules for selected objects.

- Service: DRS (DRS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/jobs/batch-transformation`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --jobs.[N].transformation_info.transformation_type
    required    string    body    - The processing rule value is **contentConditionalFilter**.
    - The configuration rule value is **configConditionalFilter**.
  --jobs.[N].transformation_info.value
    required    string    body    Filter criteria. The processing rule value is a SQL statement, and the configuration rule value is config. The value contains a maximum of 256 characters.
  --jobs.[N].config_transformation.col_names
    optional    string    body    Column name The value contains a maximum of 256 characters.
  --jobs.[N].config_transformation.db_name
    optional    string    body    Database name. The value contains a maximum of 256 characters.
  --jobs.[N].config_transformation.db_table_name
    optional    string    body    Database name and table name.
  --jobs.[N].config_transformation.indexs
    optional    string    body    Index that requires optimization. The value contains a maximum of 256 characters.
  --jobs.[N].config_transformation.prim_key_or_index
    optional    string    body    Primary key or unique index The value contains a maximum of 256 characters.
  --jobs.[N].config_transformation.table_name
    optional    string    body    Table name. The value contains a maximum of 256 characters.
  --jobs.[N].config_transformation.values
    optional    string    body    Filtering criteria. The value contains a maximum of 256 characters.
  --jobs.[N].job_id
    optional    string    body    Task ID.
  --jobs.[N].object_info.[N].id
    optional    string    body    Database object and database table name, for example, hec-*-*-drs_test1.
  --jobs.[N].object_info.[N].select
    optional    string    body    Whether to select advanced configuration. The value is true.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS BatchChangeData/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS BatchChangeData/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "jobs": [
      {
        "config_transformation": {
          "col_names": "string",
          "db_name": "string",
          "db_table_name": "string",
          "indexs": "string",
          "prim_key_or_index": "string",
          "table_name": "string",
          "values": "string"
        },
        "job_id": "string",
        "object_info": [
          {
            "id": "string",
            "select": "string"
          }
        ],
        "transformation_info": {
          "transformation_type": "contentConditionalFilter",
          "value": "string"
        }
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
hcloud DRS BatchChangeData/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  results.[N].id
    string    Task ID.
  results.[N].status
    string    Status.
  results.[N].error_code
    string    Error code.
  results.[N].error_msg
    string    Error message.
  count
    integer    Total number.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "results": [
    {
      "id": "e894593d-5e0a-4652-af7e-1b0c239jb201",
      "status": "success"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
