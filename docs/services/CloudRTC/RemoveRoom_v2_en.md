# RemoveRoom

Dismisses a room and removes all users from the room.

- Service: CloudRTC (CloudRTC)
- API Version: v2
- Request: `POST /v2/apps/{{app_id}}/rooms/{{room_id}}/dismiss`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Project-Id
    optional    string    header    Project ID. This parameter is mandatory when AK/SK-based authentication is used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --app_id
    required    string    path    Application ID
  --room_id
    required    string    path    Room ID.
```

## Examples

1. Run `hcloud CloudRTC RemoveRoom/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudRTC RemoveRoom/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "app_id": "value",
    "room_id": "value"
  }
}
```

```bash
hcloud CloudRTC RemoveRoom/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "RTC.00001003",
  "error_msg": "InvalidParameterValue"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "RTC.00001003",
  "error_msg": "InvalidParameterValue"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "RTC.00002xxx",
  "error_msg": "InternalError"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
