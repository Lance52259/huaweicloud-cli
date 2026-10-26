# ListEvents

This API is used to query the server event list.

- Service: CloudDC (CloudDC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/physicalservers/events`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --from
    required    string    query    Query start time. The value is a timestamp (ms). The value of **from** must be less than that of **to**.
  --to
    required    string    query    Query end time. The value is a timestamp (ms). The value of **from** must be less than that of **to**.
  --event_level
    optional    string    query    Event severity. The options are **critical**, **major**, **minor**, and **info**.
  --limit
    optional    integer    query    Page size.
  --offset
    optional    integer    query    Pagination offset.
  --resource_id
    optional    string    query    Alarm resource ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CloudDC ListEvents --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudDC ListEvents --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "event_level": "value",
    "from": "value",
    "limit": 1,
    "offset": 1,
    "resource_id": "value",
    "to": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CloudDC ListEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  events.[N].event_id
    string    Event ID.
  events.[N].message_id
    string    Description ID.
  events.[N].event_message
    string    Event description.
  events.[N].event_level
    string    Event severity. The options are critical, major, minor, and info.
  events.[N].status
    string    Event status.
  events.[N].resource_id
    string    Resource ID, which contains a maximum of 128 characters.
  events.[N].time
    integer    Event time, recorded in milliseconds using a unix timestamp.
  events.[N].origin_event
    string    Original event, which contains a maximum of 4,096 characters.
  count
    integer    Total number of events in an event list.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 0,
  "events": [
    {
      "event_id": "string",
      "event_level": "critical",
      "event_message": "string",
      "message_id": "string",
      "origin_event": "string",
      "resource_id": "string",
      "status": "string",
      "time": 0
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
