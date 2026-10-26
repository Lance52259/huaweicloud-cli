# ListEventSchemaVersions

This API is used to obtain the list of event schema versions.

- Service: EG (EG)
- API Version: v1
- Request: `GET /v1/{{project_id}}/schemas/{{schema_id}}/versions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --schema_id
    required    string    path    ID of the event schema.
  --limit
    optional    integer    query    Number of records displayed on each page. The value must be within the range [1, 1000].
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
  --sort
    optional    string    query    Sorting mode of the query results.
  --version
    optional    string    query    Version of the event schema.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EG ListEventSchemaVersions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EG ListEventSchemaVersions --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "schema_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "sort": "value",
    "version": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EG ListEventSchemaVersions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of records.
  size
    integer    Number of records displayed on the current page.
  items.[N].id
    string    ID of the event schema version.
  items.[N].version
    integer    Version number of the event schema.
  items.[N].created_time
    string    Time when the event schema is created.
  items.[N].updated_time
    string    Time when the event schema is updated.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "created_time": "2021-12-09 09:00:00",
      "id": "6f70e150-f20c-4c22-85aa-78ceecd52b98",
      "updated_time": "2021-12-09 09:00:00",
      "version": 1
    }
  ],
  "size": 1,
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
