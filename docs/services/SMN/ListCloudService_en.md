# ListCloudService

This API is used to query the list of authorized cloud services.

- Service: SMN (SMN)
- API Version: v2
- Request: `GET /v2/notifications/cloud_service`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud SMN ListCloudService --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Unique request ID.
  cloud_services.[N].name
    string    Cloud service name.
  cloud_services.[N].show_name
    string    Display name of a cloud service.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cloud_services": [
    {
      "name": "obs",
      "show_name": "OBS"
    },
    {
      "name": "vod",
      "show_name": "VOD"
    },
    {
      "name": "mts",
      "show_name": "MPC"
    },
    {
      "name": "live",
      "show_name": "LIVE"
    },
    {
      "name": "CTS",
      "show_name": "CTS"
    }
  ],
  "request_id": "c9ebc04c4a6045469515c329f4737832"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
