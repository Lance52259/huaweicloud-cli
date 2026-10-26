# ListPeerConfigurationSupportedDevices

Querying the Devices Vendor/Model/Version that can export VPN connection configurations

- Service: VPN (VPN)
- API Version: v5
- Request: `GET /v5/{{project_id}}/peer-configuration/supported-devices`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud VPN ListPeerConfigurationSupportedDevices --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies a request ID.
  supported_devices
    array    -
  supported_devices.platform
    string    Device Model
  supported_devices.vendor
    string    Device Vendor
  supported_devices.version
    string    Device Version
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "string",
  "supported_devices": [
    {
      "platform": "USG",
      "vendor": "Huawei",
      "version": "6655F"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
