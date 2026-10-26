# DeleteApp

This API is used to delete an application.

- Service: CloudRTC (CloudRTC)
- API Version: v2
- Request: `DELETE /v2/apps/{{app_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Project-Id
    optional    string    header    Project ID. This parameter is mandatory when AK/SK-based authentication is used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory when AK/SK-based authentication is used.
  --app_id
    required    string    path    Application ID.
```

## Examples

```bash
hcloud CloudRTC DeleteApp/v2 --cli-profile=profileName --app_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
