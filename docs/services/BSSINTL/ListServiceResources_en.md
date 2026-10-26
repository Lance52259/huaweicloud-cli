# ListServiceResources

This API is used to query the resource type code and name by associated cloud service on the partner sales platform and to query the price of a pay-per-use or yearly/monthly product.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `GET /v2/products/service-resources`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Language:zh_CN: Chinese.en_US: English.Default value: zh_CN
  --service_type_code
    required    string    query    Cloud service type code. For example, the cloud service type code of OBS is hws.service.type.obs. To obtain a specific service type, call the API in Querying Cloud Service Types.
  --limit
    optional    integer    query    Number of records queried each time. The default value is 10.
  --offset
    optional    integer    query    Offset, which starts from 0. The default value is 0.  NOTE: This parameter is used for pagination. Retain its default value 0 if pagination is not required. offset indicates the offset relative to the first data record among all that meets the conditions configured. If you set offset to 1, the second and subsequent data records are returned. For example, there are 10 data records, and if you set limit to 10 and offset to 1, the second to the tenth data records are returned.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud BSSINTL ListServiceResources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BSSINTL ListServiceResources --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "service_type_code": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud BSSINTL ListServiceResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total number.
  infos.[N].basic_info.resource_type_code
    string    Resource type code. Example: hws.resource.type.general.
  infos.[N].basic_info.product_owner_service
    string    Code of the service where a resource belongs. Example: hws.service.type.offline.
  infos.[N].basic_info.name
    string    Resource type. Example: general specifications.
  infos.[N].basic_info.description
    string    Resource type description.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "infos": [
    {
      "basic_info": {
        "description": "general specifications",
        "name": "general specifications",
        "product_owner_service": "hws.service.type.offline",
        "resource_type_code": "hws.resource.type.general"
      }
    },
    {
      "basic_info": {
        "description": "fixed bandwidth",
        "name": "fixed bandwidth",
        "product_owner_service": "hws.service.type.vpc",
        "resource_type_code": "hws.resource.type.bandwidth"
      }
    },
    {
      "basic_info": {
        "description": "EIP",
        "name": "EIP",
        "product_owner_service": "hws.service.type.vpc",
        "resource_type_code": "hws.resource.type.ip"
      }
    },
    {
      "basic_info": {
        "description": "ECS image",
        "name": "ECS image",
        "product_owner_service": "hws.service.type.ec2",
        "resource_type_code": "hws.resource.type.vm.image"
      }
    },
    {
      "basic_info": {
        "description": "ECS",
        "name": "ECS",
        "product_owner_service": "hws.service.type.ec2",
        "resource_type_code": "hws.resource.type.vm"
      }
    }
  ],
  "total_count": 5
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
