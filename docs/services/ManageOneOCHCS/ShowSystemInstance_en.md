# ShowSystemInstance

Querying Basic Information of an Interconnected System by the system identifier. This API is only used for WAN scenario.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/system-access/v1/access/instance/{{instanceId}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --instanceId
    required    string    path    Indicates the system identifier.
```

## Examples

```bash
hcloud ManageOneOCHCS ShowSystemInstance --cli-profile=profileName --instanceId=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
