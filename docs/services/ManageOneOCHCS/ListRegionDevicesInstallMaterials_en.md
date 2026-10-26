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

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ListRegionDevicesInstallMaterials --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ListRegionDevicesInstallMaterials --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS ListRegionDevicesInstallMaterials --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
