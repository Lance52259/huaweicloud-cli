# ListEventSources

This API is used to obtain the list of event sources that meet certain conditions. For example, you can specify an event channel ID to obtain all event sources in this channel.

- Service: EG (EG)
- API Version: v1
- Request: `GET /v1/{{project_id}}/sources`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --channel_id
    optional    string    query    ID of the event channel.
  --fuzzy_label
    optional    string    query    Label of the event source. It is used for fuzzy match.
  --fuzzy_name
    optional    string    query    Name of the event source. It is used for fuzzy match.
  --limit
    optional    integer    query    Number of records displayed on each page. The value must be within the range [1, 1000].
  --name
    optional    string    query    Name of the event source. It is used for exact match.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
  --provider_type
    optional    string    query    Type of the provider.
  --sort
    optional    string    query    Sorting mode of the query results.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EG ListEventSources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EG ListEventSources --skeleton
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
    "fuzzy_label": "value",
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
hcloud EG ListEventSources --cli-profile=profileName --cli-jsonInput=request.json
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
    string    ID of the event source.
  items.[N].name
    string    Name of the event source.
  items.[N].label
    string    Label of the event source.
  items.[N].description
    string    Description of the event source.
  items.[N].provider_type
    string    Type of the event source provider, which can be OFFICIAL (official cloud service event source), CUSTOM (custom event source), or PARTNER (partner event source).
  items.[N].event_types.[N].name
    string    Name of the event type.
  items.[N].event_types.[N].description
    string    Description of the event type.
  items.[N].created_time
    string    UTC time when the event source is created.
  items.[N].updated_time
    string    UTC time when the event source is updated.
  items.[N].channel_id
    string    ID of the event channel to which the event source belongs.
  items.[N].channel_name
    string    Name of the event channel to which the event source belongs.
  items.[N].type
    string    Type of the event source.
  items.[N].detail
    object    Connection information encapsulated in JSON format in the message instance, such as the instance_id field of the RabbitMQ instance, vhost field of the virtual host, queue field, username, and password.
  items.[N].status
    string    Status of the custom event source.
  items.[N].error_info.error_code
    string    Error code.
  items.[N].error_info.error_detail
    string    Error details.
  items.[N].error_info.error_msg
    string    Error message.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "channel_id": "bd14144e-8f3c-43d6-bdfd-bf09b52c2b96",
      "channel_name": "channel",
      "created_time": "2021-12-09 09:00:00",
      "description": "first event source",
      "detail": "{\"instance_id\":\"ac14144e-9v3c-43d6-acfd-bf09b52c98uy\",\"user_name\":\"rabbitmq_user\",\"password\":\"changeme\",\"vhost_name\":\"vhost_name\",\"queue_name\":\"queue_name\"}",
      "error_info": {
        "error_code": "EGS.00511000",
        "error_detail": "unknown",
        "error_msg": "internal server error, unknown"
      },
      "event_types": [
        {
          "description": "Service API call type event.",
          "name": "OBS:CloudTrace:ApiCall"
        }
      ],
      "id": "90e0b962-c6c1-438c-ba8a-3024fe592bda",
      "label": "first-source",
      "name": "first-source",
      "provider_type": "CUSTOM",
      "status": "RUNNING",
      "type": "RABBITMQ",
      "updated_time": "2021-12-09 09:00:00"
    }
  ],
  "size": 1,
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
