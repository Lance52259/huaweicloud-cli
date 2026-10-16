# ResizeInstanceVolume

This API is used to scale up the storage space of a DB instance.

- Service: DDS (DDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/enlarge-volume`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Specifies the instance ID, which can be obtained by calling the API for querying instances and details. If you do not have an instance, you can call the API used for creating an instance.
  --volume.size
    required    string    body    Specifies the requested disk capacity. The value must be an integer multiple of 10 and greater than the current storage space.
    - In a cluster instance, this parameter indicates the storage space of shard nodes. The value range is from 10 GB to 2000 GB.
    - In a replica set instance, this parameter indicates the disk capacity of the DB instance to be expanded. The value range is from 10 GB to 3000 GB.
    - In a single node instance, this parameter indicates the disk capacity of the DB instance to be expanded. The value range is from 10 GB to 1000 GB.
  --is_auto_pay
    optional    boolean    body    Whether the order is automatically paid from your account when you scale up the storage of a yearly/monthly DB instance. This parameter does not affect the payment mode of automatic renewal.
    - true: indicates that the order is automatically paid from the account.
    - false: indicates that the order is manually paid from the account. The default value is false.
  --volume.group_id
    optional    string    body    Specifies the group ID.
    - For a cluster instance, this parameter is set to the ID of the shard group.
    - This parameter is not transferred for replica set and single node instances.
  --volume.node_ids.[N]
    optional    array<string>    body    This parameter is required when the disk capacity of the read replica of a replica set instance is expanded. Only one element can be transferred in the list.
```

## Examples

1. Run `hcloud DDS ResizeInstanceVolume --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDS ResizeInstanceVolume --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "is_auto_pay": true,
    "volume": {
      "group_id": "value",
      "node_ids": [
        {}
      ],
      "size": "value"
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DDS ResizeInstanceVolume --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Indicates the task ID.
  order_id
    string    The order ID. This parameter is returned only when the storage capacity of a yearly/monthly DB instance is expanded.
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
