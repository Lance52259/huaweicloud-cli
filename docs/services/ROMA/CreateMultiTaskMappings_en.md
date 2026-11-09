# CreateMultiTaskMappings

Create combined task mappings.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `POST /v2/{{project_id}}/fdi/instances/{{instance_id}}/multi-tasks/{{task_id}}/mappings`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --task_id
    required    string    path    Task ID, the unique identifier of a task.
  --source_datasource_id
    required    string    body    Data source ID at the source.
  --target_datasource_id
    required    string    body    Data source ID at the destination.
  --ext_info.server_id
    optional    string    body    MySQL server ID.
  --mapping_columns.[N].source_column
    optional    string    body    Source field.
  --mapping_columns.[N].source_column_length
    optional    integer    body    Source field length.
  --mapping_columns.[N].source_column_type
    optional    string    body    Source field type.
  --mapping_columns.[N].target_column
    optional    string    body    Destination field.
  --mapping_columns.[N].target_column_length
    optional    integer    body    Destination field length.
  --mapping_columns.[N].target_column_type
    optional    string    body    Destination field type.
  --source_columns.[N].decimal_digits
    optional    integer    body    Number of decimal places. If the value is not a number, null is returned.
  --source_columns.[N].field_length
    optional    integer    body    Field length.
  --source_columns.[N].field_name
    optional    string    body    Field name.
  --source_columns.[N].null_able
    optional    boolean    body    Indicates whether it can be null.
  --source_columns.[N].partition_column
    optional    boolean    body    Whether it is a partition field.
  --source_columns.[N].primary
    optional    string    body    Whether it is a primary key field.
  --source_columns.[N].unique
    optional    string    body    Whether it is a unique key field.
  --source_table
    optional    string    body    Source table name.
  --target_columns.[N].decimal_digits
    optional    integer    body    Number of decimal places. If the value is not a number, null is returned.
  --target_columns.[N].field_length
    optional    integer    body    Field length.
  --target_columns.[N].field_name
    optional    string    body    Field name.
  --target_columns.[N].null_able
    optional    boolean    body    Indicates whether it can be null.
  --target_columns.[N].partition_column
    optional    boolean    body    Whether it is a partition field.
  --target_columns.[N].primary
    optional    string    body    Whether it is a primary key field.
  --target_columns.[N].unique
    optional    string    body    Whether it is a unique key field.
  --target_table
    optional    string    body    Destination table name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA CreateMultiTaskMappings --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA CreateMultiTaskMappings --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "ext_info": {
      "server_id": 1111
    },
    "mapping_columns": [
      {
        "source_column": "ID",
        "source_column_length": 100,
        "source_column_type": "VARCHAR",
        "target_column": "ID",
        "target_column_length": 100,
        "target_column_type": "VARCHAR"
      }
    ],
    "source_columns": [
      {
        "decimal_digits": 5,
        "field_length": 10,
        "field_name": "colA",
        "null_able": true,
        "partition_column": true,
        "primary": "1",
        "unique": "1"
      }
    ],
    "source_datasource_id": "30969b205e8f4392a25fb321112d1753",
    "source_table": "Schema.Table1",
    "target_columns": [
      {
        "decimal_digits": 5,
        "field_length": 10,
        "field_name": "colA",
        "null_able": true,
        "partition_column": true,
        "primary": "1",
        "unique": "1"
      }
    ],
    "target_datasource_id": "30969b205e8f4392a25fb321112d1753",
    "target_table": "Schema.Table2"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "task_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA CreateMultiTaskMappings --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  mapping_id
    string    Unique ID of a mapping.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```
### Error response example (HTTP 400)

```json
{
  "error_code": "FDI.3150",
  "error_msg": "The task list is empty."
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "FDI.3083",
  "error_msg": "One or more scheduled tasks are not configured with scheduled plans."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
