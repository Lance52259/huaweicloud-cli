# ListAvailableZonesV2

This API is used to query AZs.

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/available-zones`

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
hcloud APIG ListAvailableZonesV2/v2 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  available_zones.[N].code
    string    AZ code.
  available_zones.[N].id
    string    Error message.
  available_zones.[N].local_name.en_us
    string    AZ name.
  available_zones.[N].local_name.zh_cn
    string    AZ name.
  available_zones.[N].name
    string    AZ name.
  available_zones.[N].port
    string    AZ port.
  available_zones.[N].specs.{*}
    boolean    Gateway editions available in the AZ.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "available_zones": [
    {
      "code": "xx-xxx-4a",
      "id": "effdcbc7d4d64a02aa1fa26b42f56533",
      "local_name": {
        "en_us": "AZ1",
        "zh_cn": "\u003cName_of_AZ1\u003e"
      },
      "name": "\u003cName_of_AZ1\u003e",
      "port": "8403",
      "specs": {
        "BASIC": true,
        "BASIC_IPV6": false,
        "ENTERPRISE": true,
        "ENTERPRISE_IPV6": false,
        "PLATINUM": true,
        "PLATINUM_IPV6": false,
        "PLATINUM_X2": false,
        "PLATINUM_X3": false,
        "PLATINUM_X4": false,
        "PLATINUM_X5": false,
        "PLATINUM_X6": false,
        "PLATINUM_X7": false,
        "PLATINUM_X8": false,
        "PROFESSIONAL": true,
        "PROFESSIONAL_IPV6": false,
        "TRIAL": true
      }
    },
    {
      "code": "xx-xxx-4b",
      "id": "a0865121f83b41cbafce65930a22a6e8",
      "local_name": {
        "en_us": "AZ2",
        "zh_cn": "\u003cName_of_AZ2\u003e"
      },
      "name": "\u003cName_of_AZ2\u003e",
      "port": "8404",
      "specs": {
        "BASIC": true,
        "BASIC_IPV6": true,
        "ENTERPRISE": true,
        "ENTERPRISE_IPV6": true,
        "PLATINUM": true,
        "PLATINUM_IPV6": false,
        "PLATINUM_X2": false,
        "PLATINUM_X3": false,
        "PLATINUM_X4": false,
        "PLATINUM_X5": false,
        "PLATINUM_X6": false,
        "PLATINUM_X7": false,
        "PLATINUM_X8": false,
        "PROFESSIONAL": true,
        "PROFESSIONAL_IPV6": true,
        "TRIAL": true
      }
    }
  ]
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "APIC.7102",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "APIC.7106",
  "error_msg": "No permissions to request for the method"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "APIC.9000",
  "error_msg": "Failed to request internal service"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
