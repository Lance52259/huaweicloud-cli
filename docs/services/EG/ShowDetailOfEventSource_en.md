# ShowDetailOfEventSource

This API is used to obtain the details of an event source.

- Service: EG (EG)
- API Version: v1
- Request: `GET /v1/{{project_id}}/sources/{{source_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --source_id
    required    string    path    ID of the event source.
```

## Examples

```bash
hcloud EG ShowDetailOfEventSource --cli-profile=profileName --project_id=value --source_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    ID of the event source.
  name
    string    Name of the event source.
  label
    string    Label of the event source.
  description
    string    Description of the event source.
  provider_type
    string    Type of the event source provider, which can be OFFICIAL (official cloud service event source), CUSTOM (custom event source), or PARTNER (partner event source).
  event_types.[N].name
    string    Name of the event type.
  event_types.[N].description
    string    Description of the event type.
  created_time
    string    UTC time when the event source is created.
  updated_time
    string    UTC time when the event source is updated.
  channel_id
    string    ID of the event channel to which the event source belongs.
  channel_name
    string    Name of the event channel to which the event source belongs.
  type
    string    Type of the event source.
  detail
    object    Connection information encapsulated in JSON format in the message instance, such as the instance_id field of the RabbitMQ instance, vhost field of the virtual host, queue field, username, and password.
  status
    string    Status of the custom event source.
  error_info.error_code
    string    Error code.
  error_info.error_detail
    string    Error details.
  error_info.error_msg
    string    Error message.
```

## Output Examples

### Successful response example (HTTP 200)

```json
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
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
