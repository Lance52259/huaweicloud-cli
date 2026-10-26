# ListAvailableZones

Query the AZ list in a resource pool.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/serviceaccess/v3.0/available-zones`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ListAvailableZones --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ListAvailableZones --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS ListAvailableZones --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
