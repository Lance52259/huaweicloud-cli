# ListEventSchemaVersions

This API is used to obtain the list of event schema versions.

- Service: EG (EG)
- API Version: v1
- Request: `GET /v1/{{project_id}}/schemas/{{schema_id}}/versions`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud EG ListEventSchemaVersions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EG ListEventSchemaVersions --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud EG ListEventSchemaVersions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
