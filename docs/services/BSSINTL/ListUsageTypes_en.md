# ListUsageTypes

This API is used to query resource usage types on the partner sales platform.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `GET /v2/products/usage-types`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Language:zh_CN: Chinese.en_US: English.Default value: zh_CN
  --limit
    optional    integer    query    Number of records queried each time. The default value is 10.
  --offset
    optional    integer    query    Offset, which starts from 0. The default value is 0.  NOTE: This parameter is used for pagination. Retain its default value 0 if pagination is not required. offset indicates the offset relative to the first data record among all that meets the conditions configured. If you set offset to 1, the second and subsequent data records are returned. For example, there are 10 data records, and if you set limit to 10 and offset to 1, the second to the tenth data records are returned.
  --resource_type_code
    optional    string    query    Resource type code. For example, the VM resource type code of ECS is hws.resource.type.vm. To obtain a specific resource type, call the API in Querying Resource Types.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud BSSINTL ListUsageTypes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BSSINTL ListUsageTypes --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "resource_type_code": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud BSSINTL ListUsageTypes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total number.
  usage_types.[N].code
    string    Usage type code, for example, reqNumber.
  usage_types.[N].name
    string    Usage type name, for example, the number of invoking times.
  usage_types.[N].resource_type_code
    string    Resource type code. For example, the resource type code of VM is hws.resource.type.vm.
  usage_types.[N].service_type_code
    string    Cloud service type code. For example, the cloud service type code of OBS is hws.service.type.obs.
  usage_types.[N].resource_type_name
    string    Resource type. For example, the resource type of ECS is Cloud Host.
  usage_types.[N].service_type_name
    string    Cloud service type. For example, the cloud service type of ECS is Elastic Cloud Server.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total_count": 1133,
  "usage_types": [
    {
      "code": "flow",
      "name": "Video connection traffic",
      "resource_type_code": "hws.resource.type.live.videoconnect",
      "service_type_code": "hws.service.type.live"
    },
    {
      "code": "reqNumber",
      "name": "Invoking times",
      "resource_type_code": "hws.resource.type.pca.quantity",
      "service_type_code": "hws.service.type.ccm"
    },
    {
      "code": "dailyalarmnum",
      "name": "Alarms",
      "resource_type_code": "hws.resource.type.aicms.cdfl",
      "resource_type_name": "Cloud Host",
      "service_type_code": "hws.service.type.aimgs",
      "service_type_name": "Elastic Cloud Server"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
