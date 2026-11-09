# PutOfficialEvents

This API is used to publish an official event to an event channel.

- Service: EG (EG)
- API Version: v1
- Request: `POST /v1/{{project_id}}/official/sources/{{source_name}}/events`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --source_name
    required    string    path    Name of the event source.
  --events.[N].data
    optional    object    body    Event payload content, which uses the format specified by the datacontenttype field. The content field complies with the description of the dataschema field.
  --events.[N].datacontenttype
    optional    string    body    Event content format. Events use the MIME format and comply with RFC 2046. For details, see https://tools.ietf.org/html/rfc2046.
  --events.[N].dataschema
    optional    string    body    URI defined by the event content schema, which complies with RFC 3986. For details, see https://tools.ietf.org/html/rfc3986#section-4.3.
  --events.[N].id
    optional    string    body    Event ID. The ID must be unique for the same event source.
  --events.[N].source
    optional    string    body    Event source. The combination of source and id uniquely identifies an event. The URI-Reference format is used. For details, see https://tools.ietf.org/html/rfc3986#section-4.1.
  --events.[N].specversion
    optional    string    body    CloudEvents protocol version. The format is major.minor.
  --events.[N].subject
    optional    string    body    Subject or object where the event occurs.
  --events.[N].time
    optional    string    body    UTC time when the event occurs. Events from the same source have the same format, which complies with RFC 3339. An example format is 2018-04-05T17:31:00Z. For details, see https://tools.ietf.org/html/rfc3339.
  --events.[N].type
    optional    string    body    Event type.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EG PutOfficialEvents --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EG PutOfficialEvents --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "events": [
      {
        "data": {
          "name": "value"
        },
        "datacontenttype": "application/json",
        "dataschema": "https://github.com/cloudevents/cloudevent.json",
        "id": "r652c3f4e52c4eab89265b7a09ae6196",
        "source": "https://example.com/storage/tenant/container",
        "specversion": "1.0",
        "subject": "mynewfile.jpg",
        "time": "2018-04-05T17:31:00Z",
        "type": "blob_created"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "source_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EG PutOfficialEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  failed_count
    integer    Number of events that fail to be published.
  events.[N].error_code
    string    Error code displayed for the publishing failure.
  events.[N].error_msg
    string    Cause of the publishing failure.
  events.[N].event_id
    string    Unique ID of the event.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "events": [
    {
      "event_id": "r652c3f4e52c4eab89265b7a09ae6196"
    }
  ],
  "failed_count": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
