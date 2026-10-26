# ShowListOfEventSample

This API is used to obtain the event example list.

- Service: EG (EG)
- API Version: v1
- Request: `GET /v1/{{project_id}}/samples`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --event_source_id
    optional    string    query    Event source of the event example.
  --event_type_name
    optional    string    query    Event type name of the event example.
  --limit
    optional    integer    query    Number of records displayed on each page. The value must be within the range [1, 1000].
  --name
    optional    string    query    Name of the event example. It is used for fuzzy match.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
  --sort
    optional    string    query    Sorting mode of the query results.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EG ShowListOfEventSample --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EG ShowListOfEventSample --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "event_source_id": "value",
    "event_type_name": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "sort": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EG ShowListOfEventSample --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number.
  size
    integer    Number of records displayed on the current page.
  items.[N].id
    string    Event example ID.
  items.[N].name
    string    Event example name.
  items.[N].content
    string    Event example content.
  items.[N].event_type_id
    string    Event type ID corresponding to the event example.
  items.[N].event_type_name
    string    Event type name corresponding to the event example.
  items.[N].event_source_id
    string    Event source ID corresponding to the event example.
  items.[N].event_source_name
    string    Name of the event source corresponding to the event example.
  items.[N].created_time
    string    Creation time.
  items.[N].updated_time
    string    Update time.
  items.[N].deleted_time
    string    Deletion time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "content": "{\"id\":\"873hegga-c24d-c3aj-847i-f0dh38d5fib6\",\"type\":\"ui:Created:PostObject\",\"dataschema\":\"http://huawei.com/item.json\",\"subject\":\"my:subject\",\"source\":\"my:source\",\"data\":{\"name\":\"Eventbridge\",\"number\":100}}",
      "created_time": "2024-02-06 09:00:00",
      "deleted_time": "2024-02-06 09:00:00",
      "event_source_id": "09b6b4f6-b3ea-49a9-b0c5-e8ee8d9f19fc",
      "event_source_name": "HC.CAE",
      "event_type_id": "6f70e150-f20c-4c22-85aa-78ceecd52b98",
      "event_type_name": "IEC:CloudTrace:ApiCall",
      "id": "6f70e150-f20c-4c22-85aa-78ceecd52b98",
      "name": "Event example 1",
      "updated_time": "2024-02-06 09:00:00"
    }
  ],
  "size": 1,
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
