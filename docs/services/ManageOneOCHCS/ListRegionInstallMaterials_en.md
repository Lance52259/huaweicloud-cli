# ListRegionInstallMaterials

Obtaining the materials required for installing MOOpsAgent on management-plane devices or tenant-plane devices in the specified region.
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
- Request: `GET /rest/moautoops/v1/agents/regions/{{regionId}}/roles/{{role}}/install/materials`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --regionId
    required    string    path    region id.
  --role
    required    string    path    Role. The value can be:
    * public   (management plane)
    * tenant   (tenant plane)
```

## Examples

```bash
hcloud ManageOneOCHCS ListRegionInstallMaterials --cli-profile=profileName --regionId=value --role=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "ntCommandExample": "cmd /c install.bat '8a620616a106ba261c32713bc81ee208c71c40df3a4381d64ee563df04e90e2d' '192.168.23.56,192.168.23.57'",
  "ntScript": "@echo off ...",
  "ntScriptSha256": "8a620616a106ba261c32713bc81ee208c71c40df3a4381d64ee563df04e90e2d",
  "posixCommandExample": "bash install.sh '8a620616a106ba261c32713bc81ee208c71c40df3a4381d64ee563df04e90e2d' '192.168.23.56,192.168.23.57'",
  "posixScript": "#!bash ...",
  "posixScriptSha256": "8a620616a106ba261c32713bc81ee208c71c40df3a4381d64ee563df04e90e2d",
  "syndicIps": "192.168.23.56,192.168.23.57",
  "syndicPorts": "9670,9671,9672,9673…"
}
```

## Common Error Codes

No built-in error code data for this service.
