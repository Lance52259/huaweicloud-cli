# GetScriptJobBatch

Query: Batch details. You can obtain the list of instances in a batch by page.
Filter criteria: pagination parameter

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/job/script/orders/{{execute_uuid}}/batches/{{batch_index}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Internationalization flag. zh-cn indicates Chinese, and en-us indicates English.
  --x-project-id
    optional    string    header    Project ID. One project corresponds to one region.
  --x-user-profile
    optional    string    header    IAM5.0 user information
  --batch_index
    required    integer    path    Batch index.
  --execute_uuid
    required    string    path    Execution ID of a script service ticket, which is obtained from the response bodies of executeJobScript and ListJobScriptOrders.
  --limit
    required    integer    query    Pagination parameter: maximum number of records returned on each page.
  --marker
    optional    integer    query    Pagination parameter: ID of the last record on the previous page.
  --status
    optional    string    query    Instance execution status
    Ready: The operation is to be performed.
    PROCESSING: The operation is in progress.
    ABNORMAL: abnormal
    CANCELED: canceled
    FINISHED: success
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC GetScriptJobBatch --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC GetScriptJobBatch --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "batch_index": 1,
    "execute_uuid": "value"
  },
  "query": {
    "limit": 1,
    "marker": 1,
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC GetScriptJobBatch --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.batch_index
    integer    Batch index, starting from 1.
  data.total_instances
    integer    Number of instances executed in a batch
  data.execute_instances.[N].id
    integer    Primary key ID
  data.execute_instances.[N].target_instance.resource_id
    string    Unique ID of an instance.
  data.execute_instances.[N].target_instance.provider
    string    Resource provider: ECS. For a single script work order, the provider of each instance is the same.
  data.execute_instances.[N].target_instance.region_id
    string    ID of the region to which a host belongs.
  data.execute_instances.[N].target_instance.type
    string    Indicates the resource type of the resource provider. If this parameter is not transferred, the default value CLOUDSERVER is used.
    CLOUDSERVER: indicates the CloudServer type.
  data.execute_instances.[N].target_instance.custom_attributes.[N].key
    string    User-defined attribute key
  data.execute_instances.[N].target_instance.custom_attributes.[N].value
    string    Indicates the value of a customized attribute.
  data.execute_instances.[N].target_instance.agent_sn
    string    Specifies the agent management ID. This parameter is to be deprecated. Do not use it.
  data.execute_instances.[N].target_instance.agent_status
    string    Indicates the agent management status. This parameter is to be deprecated. Do not use it.
  data.execute_instances.[N].target_instance.properties.host_name
    string    Host name
    Unchecked: length
  data.execute_instances.[N].target_instance.properties.fixed_ip
    string    Internal network IP address
    Unverified:
    Format, length
  data.execute_instances.[N].target_instance.properties.floating_ip
    string    Elastic IP address
    Unverified:
    Format, length
  data.execute_instances.[N].target_instance.properties.region_id
    string    Regions
    Unverified:
    length
  data.execute_instances.[N].target_instance.properties.zone_id
    string    Availability Zone
  data.execute_instances.[N].target_instance.properties.application
    string    This parameter is available only for the CMDB application view. which is similar to the cloud services on the management plane.
  data.execute_instances.[N].target_instance.properties.group
    string    CMDB group. This parameter is available only for the CMDB application view. which is similar to the schema of the management plane.
  data.execute_instances.[N].target_instance.properties.project_id
    string    Project ID of an instance.
    
    Consumption is required. It is recommended that this field be mandatory.
    Unchecked length
  data.execute_instances.[N].gmt_created
    integer    Creation time.
  data.execute_instances.[N].gmt_finished
    integer    Completion time
  data.execute_instances.[N].execute_costs
    integer    Time consumed, in seconds.
  data.execute_instances.[N].status
    string    Instance execution status
  data.execute_instances.[N].message
    string    Instance execution logs
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "batch_index": 1,
    "execute_instances": [
      {
        "execute_costs": 311031,
        "gmt_created": 1697946452436,
        "gmt_finished": 1697946763467,
        "id": 1588,
        "message": "Script execution result",
        "status": "CANCELED",
        "target_instance": {
          "agent_sn": "agent_sn",
          "properties": {
            "fixed_ip": "x.x.x.x",
            "host_name": "host_name",
            "region_id": "cn-north-7",
            "zone_id": "cn-north-7c"
          },
          "resource_id": "resource_id"
        }
      }
    ],
    "total_instances": 1
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
