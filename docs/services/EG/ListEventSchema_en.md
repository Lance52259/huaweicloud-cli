# ListEventSchema

This API is used to obtain the list of event schemas, including system event schemas and custom event schemas.

- Service: EG (EG)
- API Version: v1
- Request: `GET /v1/{{project_id}}/schemas`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fuzzy_name
    optional    string    query    Name of the event schema. It is used for fuzzy match.
  --limit
    optional    integer    query    Number of records displayed on each page. The value must be within the range [1, 1000].
  --name
    optional    string    query    Name of the event schema. It is used for exact match.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
  --provider_type
    optional    string    query    Type of the provider.
  --sort
    optional    string    query    Sorting mode of the query results.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EG ListEventSchema --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EG ListEventSchema --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "fuzzy_name": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "provider_type": "value",
    "sort": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EG ListEventSchema --cli-profile=profileName --cli-jsonInput=request.json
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
    string    ID of the event schema.
  items.[N].name
    string    Name of the event schema. The value must be unique under a tenant.
  items.[N].description
    string    Description of the event schema.
  items.[N].compatibility
    string    Compatibility of the event schema.
  items.[N].provider_type
    string    Type of the event source provider, which can be OFFICIAL (official event source) or CUSTOM (custom event source).
  items.[N].format
    string    Format of the event schema.
  items.[N].number_of_versions
    integer    Number of event schema versions.
  items.[N].event_type_id
    string    Event type ID.
  items.[N].event_type_name
    string    Name of the event type.
  items.[N].event_source_id
    string    ID of the event source.
  items.[N].event_source_name
    string    Event source name.
  items.[N].event_source_label
    string    Event source label.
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
      "compatibility": "NONE",
      "created_time": "2021-12-09 09:00:00",
      "description": "Schema definition for a file upload event.",
      "event_source_id": "95630215-05af-4ef7-9eb9-c3c075bbbdec",
      "event_source_label": "Intelligent EdgeCloud (IEC)",
      "event_source_name": "HC.IEC",
      "event_type_id": "0cdbba1c-ab7c-4644-b4ac-5ddfc183af94",
      "event_type_name": "CBH:CloudTrace:SystemAction",
      "format": "OPENAPI_3_0",
      "id": "2a0ee4f2-78a4-4122-80af-7455e37f64ee",
      "name": "file.upload",
      "number_of_versions": 1,
      "provider_type": "CUSTOM",
      "updated_time": "2021-12-09 09:00:00"
    }
  ],
  "size": 1,
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
