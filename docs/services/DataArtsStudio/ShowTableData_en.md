# ShowTableData

Table data Preview

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/datamap/entities/guid/{{guid}}/preview`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance
    required    string    header    Instance Id
  --guid
    required    string    path    guid
  --data_connection_id
    optional    string    query    data connection id
  --database
    optional    string    query    database name
  --queue
    optional    string    query    queue name
  --schema
    optional    string    query    schema name
  --source_type
    optional    string    query    source type
  --table
    optional    string    query    table name
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ShowTableData --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ShowTableData --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "guid": "value",
    "project_id": "value"
  },
  "query": {
    "data_connection_id": "value",
    "database": "value",
    "queue": "value",
    "schema": "value",
    "source_type": "value",
    "table": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ShowTableData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  rows.[N].[N]
    array<object>    data info
  schema.[N]
    array<object>    column info array
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "rows": null,
  "schema": [
    {
      "name": "string"
    },
    {
      "school": "string"
    },
    {
      "id": "int"
    },
    {
      "address": "string"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
