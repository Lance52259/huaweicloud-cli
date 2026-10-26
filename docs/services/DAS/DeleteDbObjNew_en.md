# DeleteDbObjNew

Delete Database object

- Service: DAS (DAS)
- API Version: v3
- Request: `DELETE /v3/{{project_id}}/connections/{{connection_id}}/delete-db-obj`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    required    string    path    Connection ID
  --db_name
    required    string    query    Database name
  --obj_type
    required    string    query    Object type
  --obj_id
    optional    string    query    Object ID
  --obj_name
    optional    string    query    Object name
  --object_sub_type
    optional    string    query    Object subtype
  --schema_name
    optional    string    query    Schema name
  --table_name
    optional    string    query    Table name
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS DeleteDbObjNew --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS DeleteDbObjNew --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "connection_id": "value",
    "project_id": "value"
  },
  "query": {
    "db_name": "value",
    "obj_id": "value",
    "obj_name": "value",
    "obj_type": "value",
    "object_sub_type": "value",
    "schema_name": "value",
    "table_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS DeleteDbObjNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
