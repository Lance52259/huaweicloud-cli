# ListCloudInfras

Query all cloud resource pools.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/serviceaccess/v3.0/cloud-infras`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --is_query_switch
    optional    boolean    query    Check resource pool attribute.
  --name
    optional    string    query    Indicates the cloud resource pool name which can be used to filter cloud resource pools. The value can contain 0 to 128 characters.
  --region_id
    optional    string    query    Indicates the region ID. The value can contain 0 to 32 characters.
  --status
    optional    string    query    Indicates the cloud resource pool status which can be used to filter cloud resource pools. The value can be init, normal, abnormal, or deprecated.
  --type
    optional    string    query    Indicates the cloud resource pool type which can be used to filter cloud resource pools. The value can be NFVI, VMWARE, FUSION_CLOUD, HWS, VRM, Power-VM, Hyper-V or CRS.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ListCloudInfras --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ListCloudInfras --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "is_query_switch": true,
    "name": "value",
    "region_id": "value",
    "status": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS ListCloudInfras --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "records": [
    {
      "access_status": "connected",
      "available_zones": null,
      "cloud_infra_attrs": {
        "records": [
          {
            "cloudInfraId": "NFVI_xian-alpha-2",
            "key": "router",
            "value": "True"
          },
          {
            "cloudInfraId": "NFVI_xian-alpha-2",
            "key": "snat",
            "value": "True"
          }
        ]
      },
      "create_time": "2018-02-03 03:49:07",
      "description": null,
      "id": "NFVI_xian-alpha-2",
      "name": "NFVI_xian-alpha-2",
      "region_id": "xian-alpha-2",
      "region_locales": "{\"zh_cn\":\"alpha-2\",\"en_us\":\"xian-alpha-2\"}",
      "region_name": "xian-alpha-2",
      "status": "normal",
      "type": "NFVI",
      "version": "V100R006C10"
    },
    {
      "access_status": "connected",
      "available_zones": null,
      "cloud_infra_attrs": {
        "records": [
          {
            "cloudInfraId": "NFVI_xian-alpha-1",
            "key": "ECSNetworkAdvancedCapability",
            "value": "True"
          },
          {
            "cloudInfraId": "NFVI_xian-alpha-1",
            "key": "networkWithoutSubnet",
            "value": "True"
          }
        ]
      },
      "create_time": "2018-02-03 03:47:25",
      "description": null,
      "id": "NFVI_xian-alpha-1",
      "name": "NFVI_xian-alpha-1",
      "region_id": "xian-alpha-1",
      "region_locales": "{\"zh_cn\":\"alpha-1\",\"en_us\":\"xian-alpha-1\"}",
      "region_name": "xian-alpha-1",
      "status": "normal",
      "type": "NFVI",
      "version": "V100R006C10"
    }
  ],
  "total": 2
}
```

## Common Error Codes

No built-in error code data for this service.
