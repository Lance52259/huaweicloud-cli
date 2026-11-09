# InstallMultiTasks

Initialize the combined task, assign task IDs, and initialize mappings.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `POST /v2/{{project_id}}/fdi/instances/{{instance_id}}/multi-tasks/init`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --auto_mapping
    optional    boolean    body    Whether to automatically create a mapping from the source to the destination.
  --ext_info.server_id
    optional    string    body    MySQL server ID.
  --source_datasource_id
    optional    string    body    Data source ID at the source.
  --target_datasource_id
    optional    string    body    Data source ID at the destination.
  --task_id
    optional    string    body    Task ID. This parameter can be left empty. If it is left empty, a task ID is automatically assigned.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA InstallMultiTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA InstallMultiTasks --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "auto_mapping": false,
    "ext_info": {
      "server_id": 1111
    },
    "source_datasource_id": "30969b205e8f4392a25fb321112d1753",
    "target_datasource_id": "30969b205e8f4392a25fb321112d1753",
    "task_id": "value"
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
hcloud ROMA InstallMultiTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].ext_info.server_id
    string    MySQL server ID.
  [N].mappings.[N].id
    string    Unique ID of a mapping.
  [N].mappings.[N].mapping.[N].source_column
    string    Source field.
  [N].mappings.[N].mapping.[N].source_column_length
    integer    Source field length.
  [N].mappings.[N].mapping.[N].source_column_type
    string    Source field type.
  [N].mappings.[N].mapping.[N].target_column
    string    Destination field.
  [N].mappings.[N].mapping.[N].target_column_length
    integer    Destination field length.
  [N].mappings.[N].mapping.[N].target_column_type
    string    Destination field type.
  [N].mappings.[N].mapping_percent
    integer    Matching percentage.
  [N].mappings.[N].source_columns.[N].field_length
    integer    Field length.
  [N].mappings.[N].source_columns.[N].field_name
    string    Field name.
  [N].mappings.[N].source_columns.[N].field_type
    string    Field type.
  [N].mappings.[N].source_table
    string    Source table name.
  [N].mappings.[N].status
    string    Mapping status.
     - AUTO
     - MANUAL
     - ADD
     - UPDATE
     - DELETE
     - USING
  [N].mappings.[N].target_columns.[N].field_length
    integer    Field length.
  [N].mappings.[N].target_columns.[N].field_name
    string    Field name.
  [N].mappings.[N].target_columns.[N].field_type
    string    Field type.
  [N].mappings.[N].target_table
    string    Destination table name.
  [N].mappings.[N].updated_time
    integer    Time of last update.
  [N].mappings_total_count
    integer    Total number of mappings.
  [N].source_app_id
    string    ID of the integration application to which the source data source belongs.
  [N].source_datasource_id
    string    Data source ID at the source.
  [N].source_datasource_name
    string    Name of the source data source.
  [N].source_datasource_type
    string    Source data source type.
  [N].target_app_id
    string    ID of the integration application to which the destination data source belongs.
  [N].target_datasource_id
    string    Data source ID at the destination.
  [N].target_datasource_name
    string    Name of the destination data source.
  [N].target_datasource_type
    string    Destination data source type.
  [N].task_id
    string    Task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  "string"
]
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
