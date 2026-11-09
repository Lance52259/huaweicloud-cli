# AddShardingNode

This API is used to add nodes for a specified cluster instance.

- Service: DDS (DDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/enlarge`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Specifies the instance ID, which can be obtained by calling the API for querying instances and details. If you do not have an instance, you can call the API used for creating an instance.
  --num
    required    string    body    Specifies the number of mongos or shard nodes to be added. A cluster instance supports up to 32 mongos nodes and 32 shard nodes.
  --spec_code
    required    string    body    Specifies the resource specification code.
  --type
    required    string    body    Specifies the object to be scaled.
    - Set the value to mongos if mongos nodes are to be added.
    - Set the value to shard if shard nodes are to be added.
  --is_auto_pay
    optional    boolean    body    Whether the order is automatically paid from your account when you add nodes to a yearly/monthly DB instance. This parameter does not affect the payment mode of automatic renewal.
    - false: indicates that the order is manually paid from the account. The default value is false.
    - true: indicates that the order is automatically paid from the account.
  --volume.size
    optional    string    body    Specifies the disk capacity of all new shards. The value range is from 10 GB to 2000 GB.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDS AddShardingNode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDS AddShardingNode --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "is_auto_pay": true,
    "num": "string",
    "spec_code": "string",
    "type": "mongos",
    "volume": {
      "size": "string"
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DDS AddShardingNode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Indicates the task ID.
  order_id
    string    The order ID. This parameter is returned only when the nodes of a yearly/monthly DB instance are added.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "04efe8e2-9255-44ae-a98b-d87cae411890"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
