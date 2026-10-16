# ListRegionDevicesInstallMaterials

Obtaining the materials required for installing MOOpsAgent on specified devices in the specified region.
|SLA Item|Definition|
|-----|-----|
|Request Success Rate| ≥99.9%|
|Availability|Tier 1|
|Data Consistency|Whether data is consistent (the inconsistency duration is shorter than 1 minute).|
|Throughput|60 times/minute|
|TP50 request delay|500 ms|
|TP99.9 request Delay|1000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /rest/moautoops/v1/agents/regions/{{regionId}}/install/materials`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --regionId
    required    string    path    region id.
  --deviceList.[N].nativeId
    optional    string    body    native id(uuid) of vm.
  --deviceList.[N].osType
    optional    string    body    OS type of the VM where MOOpsAgent is to be installed. The value can be:
    * posix  (Linux)
    * nt     (Windows)
  --deviceList.[N].sn
    optional    string    body    This parameter is discarded and is not recommended. To use it, contact Huawei engineers.
```

## Examples

1. Run `hcloud ManageOneOCHCS ListRegionDevicesInstallMaterials --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ListRegionDevicesInstallMaterials --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "deviceList": [
      {
        "nativeId": "value",
        "osType": "value",
        "sn": "value"
      }
    ]
  },
  "path": {
    "regionId": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS ListRegionDevicesInstallMaterials --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "commandExample": "bash install.sh '8a620616a106ba261c32713bc81ee208c71c40df3a4381d64ee563df04e90e2d' '192.168.23.56,192.168.23.57'",
  "regionInstallScript": "#!bash ...",
  "scriptSha256": "8a620616a106ba261c32713bc81ee208c71c40df3a4381d64ee563df04e90e2d",
  "syndicIps": "192.168.23.56,192.168.23.57",
  "syndicPorts": "9670,9671,9672,9673…"
}
```

## Common Error Codes

No built-in error code data for this service.
