# ListInstancesBatch

Obtain the batching result based on the batching policy. Only automatic batching is supported.
The rules are as follows:
1. All instances in a batch must belong to the same region.
     * 2. All instances in a batch must belong to the same AZ.
     * 3. All instances in a batch must belong to the same application.
     * 4. The number of instances in the same group in a single batch does not exceed 50%. (except when there is only one instance in grouping);
     * 5. The number of nodes in each of the first three batches cannot exceed 10.
     * 6. The number of instances in each batch cannot exceed 10.
   The total number of machines is 200.

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/instances/batches`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Internationalization flag. zh-cn indicates Chinese, and en-us indicates English.
  --x-project-id
    optional    string    header    Project ID.
  --x-user-profile
    optional    string    header    Specifies the IAM 5.0 user information.
  --batch_strategy
    required    string    body    Batching policy: Only automatic batching is supported.
  --target_instances.[N].provider
    required    string    body    Resource provider: ECS. For a single script work order, the provider of each instance is the same.
  --target_instances.[N].region_id
    required    string    body    ID of the region to which a host belongs.
  --target_instances.[N].resource_id
    required    string    body    Unique ID of an instance.
  --target_instances.[N].type
    required    string    body    Indicates the resource type of the resource provider. If this parameter is not transferred, the default value CLOUDSERVER is used.
    CLOUDSERVER: indicates the CloudServer type.
  --target_instances.[N].agent_sn
    optional    string    body    Specifies the agent management ID. This parameter is to be deprecated. Do not use it.
  --target_instances.[N].agent_status
    optional    string    body    Indicates the agent management status. This parameter is to be deprecated. Do not use it.
  --target_instances.[N].custom_attributes.[N].key
    optional    string    body    User-defined attribute key
  --target_instances.[N].custom_attributes.[N].value
    optional    string    body    Indicates the value of a customized attribute.
  --target_instances.[N].properties.application
    optional    string    body    This parameter is available only for the CMDB application view. which is similar to the cloud services on the management plane.
  --target_instances.[N].properties.fixed_ip
    optional    string    body    Internal network IP address
    Unverified:
    Format, length
  --target_instances.[N].properties.floating_ip
    optional    string    body    Elastic IP address
    Unverified:
    Format, length
  --target_instances.[N].properties.group
    optional    string    body    CMDB group. This parameter is available only for the CMDB application view. which is similar to the schema of the management plane.
  --target_instances.[N].properties.host_name
    optional    string    body    Host name
    Unchecked: length
  --target_instances.[N].properties.project_id
    optional    string    body    Project ID of an instance.
    
    Consumption is required. It is recommended that this field be mandatory.
    Unchecked length
  --target_instances.[N].properties.region_id
    optional    string    body    Regions
    Unverified:
    length
  --target_instances.[N].properties.zone_id
    optional    string    body    Availability Zone
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC ListInstancesBatch --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC ListInstancesBatch --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "batch_strategy": "AUTO_BATCH",
    "target_instances": [
      {
        "agent_sn": "7aec98ca0edd45bc8145005c1892cb3a",
        "agent_status": "ONLINE",
        "custom_attributes": [
          {
            "key": "1kkkkkk",
            "value": "1lhkjh"
          }
        ],
        "properties": {
          "application": "string",
          "fixed_ip": "192.168.0.163",
          "floating_ip": "1.1.1.1",
          "group": "string",
          "host_name": "coc-cdr001-0002",
          "project_id": "1076d5e8a93f4fd383ad8b40498fcf7d",
          "region_id": "cn-north-7",
          "zone_id": "cn-north-7a"
        },
        "provider": "string",
        "region_id": "string",
        "resource_id": "66006c8e-dc6b-45bb-a65b-6f8a3700392f",
        "type": "CLOUDSERVER"
      }
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC ListInstancesBatch --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.[N].batch_index
    integer    Batch ID
  data.[N].target_instances.[N].resource_id
    string    Unique ID of an instance.
  data.[N].target_instances.[N].provider
    string    Resource provider: ECS. For a single script work order, the provider of each instance is the same.
  data.[N].target_instances.[N].region_id
    string    ID of the region to which a host belongs.
  data.[N].target_instances.[N].type
    string    Indicates the resource type of the resource provider. If this parameter is not transferred, the default value CLOUDSERVER is used.
    CLOUDSERVER: indicates the CloudServer type.
  data.[N].target_instances.[N].custom_attributes.[N].key
    string    User-defined attribute key
  data.[N].target_instances.[N].custom_attributes.[N].value
    string    Indicates the value of a customized attribute.
  data.[N].target_instances.[N].agent_sn
    string    Specifies the agent management ID. This parameter is to be deprecated. Do not use it.
  data.[N].target_instances.[N].agent_status
    string    Indicates the agent management status. This parameter is to be deprecated. Do not use it.
  data.[N].target_instances.[N].properties.host_name
    string    Host name
    Unchecked: length
  data.[N].target_instances.[N].properties.fixed_ip
    string    Internal network IP address
    Unverified:
    Format, length
  data.[N].target_instances.[N].properties.floating_ip
    string    Elastic IP address
    Unverified:
    Format, length
  data.[N].target_instances.[N].properties.region_id
    string    Regions
    Unverified:
    length
  data.[N].target_instances.[N].properties.zone_id
    string    Availability Zone
  data.[N].target_instances.[N].properties.application
    string    This parameter is available only for the CMDB application view. which is similar to the cloud services on the management plane.
  data.[N].target_instances.[N].properties.group
    string    CMDB group. This parameter is available only for the CMDB application view. which is similar to the schema of the management plane.
  data.[N].target_instances.[N].properties.project_id
    string    Project ID of an instance.
    
    Consumption is required. It is recommended that this field be mandatory.
    Unchecked length
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "batch_index": 1,
      "target_instances": [
        {
          "agent_sn": "7aec98ca0edd45bc8145005c1892cb3a",
          "agent_status": "ONLINE",
          "custom_attributes": [
            {
              "key": "1kkkkkk",
              "value": "1lhkjh"
            }
          ],
          "properties": {
            "application": "string",
            "fixed_ip": "192.168.0.163",
            "floating_ip": "1.1.1.1",
            "group": "string",
            "host_name": "coc-cdr001-0002",
            "project_id": "1076d5e8a93f4fd383ad8b40498fcf7d",
            "region_id": "cn-north-7",
            "zone_id": "cn-north-7a"
          },
          "provider": "string",
          "region_id": "string",
          "resource_id": "66006c8e-dc6b-45bb-a65b-6f8a3700392f",
          "type": "CLOUDSERVER"
        }
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
