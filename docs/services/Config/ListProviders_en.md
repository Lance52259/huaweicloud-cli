# ListProviders

This API is used to query providers, resources, and regions supported by Config.

- Service: Config (Config)
- API Version: v1
- Request: `GET /v1/resource-manager/domains/{{domain_id}}/providers`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Specifies the language of the information to return. The default value is zh-cn.
  --domain_id
    required    string    path    Specifies the domain ID.
  --limit
    optional    integer    query    Specifies the maximum number of records to return.
  --offset
    optional    integer    query    Specifies the pagination offset.
  --track
    optional    string    query    Indicates whether resources are collected by default.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Config ListProviders --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config ListProviders --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "track": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Config ListProviders --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resource_providers.[N].provider
    string    Specifies the provider name.
  resource_providers.[N].display_name
    string    Specifies the display name of the cloud service. You can set the language by configuring X-Language in the request header.
  resource_providers.[N].category_display_name
    string    Specifies the display name of the provider category. You can set the language by configuring X-Language in the request header.
  resource_providers.[N].resource_types.[N].name
    string    Specifies the resource type name.
  resource_providers.[N].resource_types.[N].display_name
    string    Specifies the display name of the resource type. You can set the language by configuring X-Language in the request header.
  resource_providers.[N].resource_types.[N].global
    boolean    Specifies whether a resource is a global resource.
  resource_providers.[N].resource_types.[N].regions.[N]
    array<string>    regionId
  resource_providers.[N].resource_types.[N].console_endpoint_id
    string    Specifies the endpoint ID of the console.
  resource_providers.[N].resource_types.[N].console_list_url
    string    Specifies the URL of the resource list page.
  resource_providers.[N].resource_types.[N].console_detail_url
    string    Specifies the URL of the resource details page.
  resource_providers.[N].resource_types.[N].track
    string    Specifies whether resources are collected by default. **tracked** indicates that resources are collected by default, and **untracked** indicates that resources are not collected by default.
  total_count
    integer    Specifies the total number of supported providers.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resource_providers": [
    {
      "category_display_name": "Compute",
      "display_name": "ECS",
      "provider": "ecs",
      "resource_types": [
        {
          "console_detail_url": "#/ecs/manager/ecsDetail?instanceId={id}",
          "console_endpoint_id": "ecm",
          "console_list_url": "#/ecs/manager/vmList",
          "display_name": "cloudservers",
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
      "category_display_name": "Networking",
      "display_name": "VPC",
      "provider": "vpc",
      "resource_types": [
        {
          "console_detail_url": "#/vpc/vpcmanager/vpcDetail/subnets?vpcId={id}",
          "console_endpoint_id": "vpc",
          "console_list_url": "#/vpcs",
          "display_name": "vpcs",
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
          "display_name": "Shared bandwidth",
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
          "display_name": "Security group",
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
          "display_name": "EIP",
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
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
