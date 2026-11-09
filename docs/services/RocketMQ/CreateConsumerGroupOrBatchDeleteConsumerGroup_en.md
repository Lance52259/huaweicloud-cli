# CreateConsumerGroupOrBatchDeleteConsumerGroup

This API is used to create a consumer group or batch deleting consumer groups.

- Service: RocketMQ (RocketMQ)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID. You can call the API for querying all instances to obtain the instance ID. The instance ID is in the response body.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --action
    optional    string    query    This parameter is used to delete consumer groups in batches. If it is not set, a consumer group will be created. **delete**: Delete consumer groups in batches.
  --broadcast
    optional    boolean    body    Whether to broadcast.
  --brokers.[N]
    optional    array<string>    body    **Definition**
    List of associated brokers.
    **Constraints**
    This parameter is required only for RocketMQ 4.8.0 instances.
    **Range**
    N/A
    **Default Value**
    N/A
  --consume_orderly
    optional    boolean    body    **Definition**
    Whether orderly consumption is enabled.
    **Constraints**
    This parameter is required only for RocketMQ 5.x instances. [Huawei Cloud Stack does not support this parameter.](tag:hcs,hcs_oemout)
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    N/A
  --enabled
    optional    boolean    body    Whether consumption is allowed.
  --group_desc
    optional    string    body    Consumer group description (0 to 200 characters).
  --groups.[N]
    optional    array<string>    body    **Definition**
    List of consumer groups to be deleted.
    **Constraints**
    Mandatory for batch consumer group deletion.
    **Range**
    N/A
    **Default Value**
    N/A
  --name
    optional    string    body    **Definition**
    Consumer group name.
    **Constraints**
    Enter 3 to 64 characters. Use only letters, digits, percent (%), vertical bars (|), hyphens (-), and underscores (_).
    Mandatory for consumer group creation.
    **Range**
    N/A
    **Default Value**
    N/A
  --retry_max_time
    optional    integer    body    Maximum number of retries (1 to 16 characters).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RocketMQ CreateConsumerGroupOrBatchDeleteConsumerGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RocketMQ CreateConsumerGroupOrBatchDeleteConsumerGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "broadcast": true,
    "brokers": [
      {}
    ],
    "consume_orderly": true,
    "enabled": true,
    "group_desc": "string",
    "groups": [
      {}
    ],
    "name": "string",
    "retry_max_time": 0
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "action": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RocketMQ CreateConsumerGroupOrBatchDeleteConsumerGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    **Definition**
    ID of the consumer group deletion task.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  name
    string    **Definition**
    Name of the created consumer group.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "8abfa7b27fd97930017fd99a8aab0165",
  "name": "consumer-group-test"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
