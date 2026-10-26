# ShowSystemInstance

Querying Basic Information of an Interconnected System by the system identifier. This API is only used for WAN scenario.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/system-access/v1/access/instance/{{instanceId}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --instanceId
    required    string    path    Indicates the system identifier.
```

## Examples

```bash
hcloud ManageOneOCHCS ShowSystemInstance --cli-profile=profileName --instanceId=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "createTime": 1482999727175,
  "hostName": "x.x.x.x",
  "lastModifyTime": 1482999727175,
  "name": "x.x.x.x",
  "nativeId": "x.x.x.x",
  "product": "controller",
  "productName": "U2000",
  "protocol": "HTTPS",
  "regionId": "1",
  "regionName": "Global",
  "systemId": "4421843397506419596",
  "vendor": "HUAWEI",
  "version": "v1"
}
```

## Common Error Codes

No built-in error code data for this service.
