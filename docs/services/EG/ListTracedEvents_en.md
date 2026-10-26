# ListTracedEvents

This API is used to obtain the event trace list.

- Service: EG (EG)
- API Version: v1
- Request: `GET /v1/{{project_id}}/traced-events`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --channel_id
    required    string    query    Channel ID.
  --end_time
    required    integer    query    End time for querying data.
  --start_time
    required    integer    query    Start time for querying data.
  --event_id
    optional    string    query    Event ID for query.
  --event_type
    optional    string    query    Event type for exact match.
  --limit
    optional    string    query    Number of items displayed on each page. The value cannot be less than 0.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
  --source_name
    optional    string    query    Event source name.
  --subscription_name
    optional    string    query    Event subscription name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EG ListTracedEvents --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EG ListTracedEvents --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "channel_id": "value",
    "end_time": 1,
    "event_id": "value",
    "event_type": "value",
    "limit": "value",
    "offset": 1,
    "source_name": "value",
    "start_time": 1,
    "subscription_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EG ListTracedEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number.
  size
    integer    Number of records displayed on the current page.
  result.[N].subscription_name
    string    Event subscription name.
  result.[N].source_name
    string    Event source name.
  result.[N].source_provider
    string    Event source provider.
  result.[N].event_type
    string    Event type.
  result.[N].event_id
    string    Event ID.
  result.[N].event_received_time
    integer    Event receiving time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "event_id": "ace774cb-d3f1-49c1-9d8b-9efd086ac9e00533366",
      "event_received_time": "1677651126823",
      "event_type": "SMN:CloudTrace:ConsoleAction",
      "source_name": "HC.SMN",
      "source_provider": "OFFICIAL",
      "subscription_name": "subscription-xxxx"
    }
  ],
  "size": 1,
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
