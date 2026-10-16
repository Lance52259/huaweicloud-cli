# ListAvailableZones

Query the AZ list in a resource pool.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/serviceaccess/v3.0/available-zones`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --access_status
    optional    string    query    Indicates the access status of the cloud resource pool. The value can be init, connected, deprecated, or deleted. Init indicates that the cloud resource pool is accessed for the first time, and this status needs to be queried on FusionSphere OpenStack.
  --cloud_infra_id
    optional    string    query    Indicates the cloud resource pool ID. The value can contain 0 to 64 characters.
  --cloud_infra_type
    optional    string    query    Indicates the cloud resource pool type. The value can be NFVI, VMWARE, FUSION_CLOUD, HWS, VRM, Power-VM, Hyper-V or CRS.
  --region_id
    optional    string    query    Indicates the region ID.
```

## Examples

1. Run `hcloud ManageOneOCHCS ListAvailableZones --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ListAvailableZones --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "access_status": "value",
    "cloud_infra_id": "value",
    "cloud_infra_type": "value",
    "region_id": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS ListAvailableZones --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "records": [
    {
      "id": "cn-region-1",
      "name": "cn-region-1",
      "status": "normal",
      "type": "openstack",
      "verions": "6.0"
    }
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.
