# ResizeInstance

This API is used to modify the specifications of a DB instance in the same or different DB instance series.

- Service: DDS (DDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/resize`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Specifies the instance ID, which can be obtained by calling the API for querying instances and details. If you do not have an instance, you can call the API used for creating an instance.
  --resize.target_spec_code
    required    string    body    **Definition:**
    The resource specification code of the new specification. For details about how to obtain the value, see the response values of flavors.spec_code in Querying Database Specifications.
    **Constraints:**
    N/A
    **Value Range:**
    N/A
    **Default Value:**
    N/A
  --is_auto_pay
    optional    boolean    body    **Definition:**
    Whether the order is automatically paid from your account when you change the class of a yearly/monthly DB instance. This parameter does not affect the payment mode of automatic renewal.
    **Constraints:**
    This parameter is invalid when the instance class is scaled down.
    **Value Range:**
    When the instance class is scaled up, this parameter can be set to:
    - true: indicates that the order is automatically paid from the account.
    - false: indicates that the order is manually paid from the account. The default value is false.
    **Default Value:**
    false
  --is_force_resize
    optional    boolean    body    **Definition:**
    Whether to forcibly change the specifications.
    **Constraints:**
    The dds mongos nodes and read replicas of a cluster instance do not support forcible specification change.
    **Value Range:**
    For specification change:
    - true: Forcibly change the specifications.
    - If this parameter is not specified, a normal specification change is performed.
    **Default Value:**
    This parameter is not specified.
  --resize.target_id
    optional    string    body    **Definition:**
    The ID of the node or instance whose specifications are to be modified. You can obtain the ID by calling the API used for querying instances. If you do not have an instance, you can call the API used for creating a DB instance.
    **Constraints:**
    N/A
    **Value Range:**
    - For a cluster instance, when you change the specifications of a mongos node, the value is the mongos node ID. When you change the specifications of a single shard group, the value is the shard group ID. When you change the specifications of multiple shard groups in batches, this parameter is not specified. When you change the specifications of a config group, the value is the config group ID.
    - For a replica set instance, the value is the DB instance ID. If you modify the specifications of a read replica, the value is the read replica ID.
    - For a single node instance, the value is the DB instance ID.
    **Default Value:**
    N/A
  --resize.target_ids.[N]
    optional    array<string>    body    **Definition:**
    IDs of the node groups whose specifications are to be modified, which can be obtained by calling the API for querying instances and details. If you do not have an instance, you can call the API used for creating a DB instance.
    **Constraints:**
    - For a cluster instance, this parameter is not transferred when the specifications of a mongos node are to be changed, when the specifications of a single shard group are to be changed, or when the specifications of a config group are to be changed. When you change the specifications of multiple shard groups in batches, the value is the IDs of the shard groups. A maximum of 16 shard groups can be selected in batches.
    - This parameter is not specified for replica set instances.
    - This parameter is not specified for single node instances.
    **Value Range:**
    N/A
    **Default Value:**
    N/A
  --resize.target_type
    optional    string    body    **Definition:**
    The object type:
    **Constraints:**
    - This parameter is mandatory for a cluster instance. To change the specifications of a mongos node, set this parameter to **mongos**. To change the specifications of a single shard or multiple shards in batches, set this parameter to **shard**. To change the specifications of a config node, set this parameter to **config**.
    - This parameter is not specified for replica set instances. If you modify the specifications of a read replica, the value is **readonly**.
    - This parameter is not specified for single node instances.
    **Value Range:**
    - mongos
    - shard
    - config
    - readonly
    **Default Value:**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDS ResizeInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDS ResizeInstance --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "is_auto_pay": true,
    "is_force_resize": true,
    "resize": {
      "target_id": "string",
      "target_ids": [
        {}
      ],
      "target_spec_code": "string",
      "target_type": "mongos"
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
hcloud DDS ResizeInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Indicates the task ID.
  order_id
    string    The order ID. This parameter is returned only when the specifications of a yearly/monthly DB instance are changed.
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
