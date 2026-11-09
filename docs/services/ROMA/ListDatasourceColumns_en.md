# ListDatasourceColumns

This API is used to obtain all fields in a table in the data source.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/fdi/instances/{{instance_id}}/datasources/{{datasource_id}}/columns`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --datasource_id
    required    string    path    Data source ID.
  --instance_id
    required    string    path    Instance ID.
  --position
    required    string    query    Task location of the data source.
     - SOURCE: Data source is at the task source.
     - TARGET: Data source is at the task destination.
  --table_name
    required    string    query    Name of the table where a field is located.
  --db_name
    optional    string    query    Database name. Only data sources of the MRSHIVE and FIHIVE types are supported.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA ListDatasourceColumns --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA ListDatasourceColumns --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "datasource_id": "value",
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "db_name": "value",
    "position": "value",
    "table_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA ListDatasourceColumns --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  columns.[N].decimal_digits
    integer    Number of decimal places. If the value is not a number, null is returned.
  columns.[N].field_length
    integer    Field length.
  columns.[N].field_name
    string    Field name.
  columns.[N].null_able
    boolean    Indicates whether it can be null.
  columns.[N].partition_column
    boolean    Whether it is a partition field.
  columns.[N].primary
    string    Whether it is a primary key field.
  columns.[N].unique
    string    Whether it is a unique key field.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
