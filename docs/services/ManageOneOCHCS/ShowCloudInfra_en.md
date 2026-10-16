# ShowCloudInfra

Query details about cloud resource pools, including the version, whether the security group is supported, whether the same network supports multiple NICs, and resource pool attribute configuration information.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/serviceaccess/v3.0/cloud-infras/{{cloud_infra_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --cloud_infra_id
    required    string    path    Indicates the cloud resource pool ID. The value can contain 0 to 64 characters.
  --access_status
    optional    string    query    Indicates the access status of the cloud resource pool. The value can be init, connected, deprecated, or deleted. Init indicates that the cloud resource pool is accessed for the first time, and this status needs to be queried on FusionSphere OpenStack.
  --is_query_switch
    optional    boolean    query    Check resource pool attribute.
```

## Examples

```bash
hcloud ManageOneOCHCS ShowCloudInfra --cli-profile=profileName --cloud_infra_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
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
      },
      {
        "cloudInfraId": "NFVI_xian-alpha-2",
        "key": "allowDuplicateNetworks",
        "value": "False"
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
}
```

## Common Error Codes

No built-in error code data for this service.
