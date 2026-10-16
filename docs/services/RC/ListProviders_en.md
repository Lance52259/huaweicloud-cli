# ListProviders

Query the list of cloud services, resources, and regions supported by RC

- Service: RC (RC)
- API Version: v1
- Request: `GET /v1/resource-center/providers`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Language for the response information, default is "zh-cn" (Chinese)
  --limit
    optional    integer    query    Maximum number of items to return
  --offset
    optional    integer    query    Pagination offset
```

## Examples

```bash
hcloud RC ListProviders --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resource_providers": [
    {
      "category_display_name": "Computing",
      "display_name": "Elastic Cloud Server ECS",
      "provider": "ecs",
      "resource_types": [
        {
          "console_detail_url": "#/ecs/manager/ecsDetail?instanceId={id}",
          "console_endpoint_id": "ecm",
          "console_list_url": "#/ecs/manager/vmList",
          "display_name": "Cloud Server",
          "global": false,
          "name": "cloudservers",
          "regions": [
            "cn-north-1",
            "cn-north-4",
            "cn-east-3",
            "cn-east-2",
            "cn-south-1",
            "cn-southwest-2",
            "ap-southeast-1",
            "ap-southeast-2",
            "ap-southeast-3",
            "af-south-1",
            "la-south-2"
          ]
        }
      ]
    },
    {
      "category_display_name": "Network",
      "display_name": "Virtual Private Cloud VPC",
      "provider": "vpc",
      "resource_types": [
        {
          "console_detail_url": "#/vpc/vpcmanager/vpcDetail/subnets?vpcId={id}",
          "console_endpoint_id": "vpc",
          "console_list_url": "#/vpcs",
          "display_name": "Virtual Private Cloud",
          "global": false,
          "name": "vpcs",
          "regions": [
            "cn-north-1",
            "cn-north-4",
            "cn-east-3",
            "cn-east-2",
            "cn-south-1",
            "cn-southwest-2",
            "ap-southeast-1",
            "ap-southeast-2",
            "ap-southeast-3",
            "af-south-1",
            "la-south-2"
          ]
        },
        {
          "console_detail_url": "#/vpc/vpcmanager/shareBandwidth?bandwidthId={id}",
          "console_endpoint_id": "vpc",
          "console_list_url": "#/vpc/vpcmanager/shareBandwidth",
          "display_name": "Shared Bandwidth",
          "global": false,
          "name": "bandwidths",
          "regions": [
            "cn-north-1",
            "cn-north-4",
            "cn-east-3",
            "cn-east-2",
            "cn-south-1",
            "cn-southwest-2",
            "ap-southeast-1",
            "ap-southeast-2",
            "ap-southeast-3",
            "af-south-1",
            "la-south-2"
          ]
        },
        {
          "console_detail_url": "#/vpc/vpcmanager/sgDetail/sgRules?instanceId={id}",
          "console_endpoint_id": "vpc",
          "console_list_url": "#/secGroups",
          "display_name": "Security Group",
          "global": false,
          "name": "securityGroups",
          "regions": [
            "cn-north-1",
            "cn-north-4",
            "cn-east-3",
            "cn-east-2",
            "cn-south-1",
            "cn-southwest-2",
            "ap-southeast-1",
            "ap-southeast-2",
            "ap-southeast-3",
            "af-south-1",
            "la-south-2"
          ]
        },
        {
          "console_detail_url": "#/vpc/vpcmanager/eipDetailNew?eipId={id}",
          "console_endpoint_id": "vpc",
          "console_list_url": "#/vpc/vpcmanager/eips",
          "display_name": "Elastic Public IP",
          "global": false,
          "name": "publicips",
          "regions": [
            "cn-north-1",
            "cn-north-4",
            "cn-east-3",
            "cn-east-2",
            "cn-south-1",
            "cn-southwest-2",
            "ap-southeast-1",
            "ap-southeast-2",
            "ap-southeast-3",
            "af-south-1",
            "la-south-2"
          ]
        }
      ]
    }
  ],
  "total_count": 2
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
