# ShowDetailOfChannel

This API is used to obtain the details about an event channel.

- Service: EG (EG)
- API Version: v1
- Request: `GET /v1/{{project_id}}/channels/{{channel_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --channel_id
    required    string    path    ID of the event channel.
  --enterprise_project_id
    optional    string    query    Enterprise project ID.
```

## Examples

```bash
hcloud EG ShowDetailOfChannel --cli-profile=profileName --project_id=value --channel_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    ID of the event channel.
  name
    string    Name of the event channel.
  description
    string    Description of the event channel.
  provider_type
    string    Event channel provider type, which can be OFFICIAL (official event channel), CUSTOM (custom event channel), or PARTNER (partner event channel).
  created_time
    string    UTC time when the event channel is created.
  updated_time
    string    UTC time when the event channel is updated.
  enterprise_project_id
    string    Enterprise project ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_time": "2021-12-09 09:00:00",
  "description": "first channel",
  "enterprise_project_id": "string",
  "id": "bd14144e-8f3c-43d6-bdfd-bf09b52c2b96",
  "name": "channel",
  "provider_type": "CUSTOM",
  "updated_time": "2021-12-09 09:00:00"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
