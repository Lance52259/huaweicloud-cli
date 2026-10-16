# UpdateConsumerGroup

This API is used to modify parameters of a specified consumer group.

- Service: RocketMQ (RocketMQ)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/instances/{{instance_id}}/groups/{{group}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group
    required    string    path    Consumer group name.
  --instance_id
    required    string    path    **Definition**
    Instance ID. You can call the API for querying all instances to obtain the instance ID. The instance ID is in the response body.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --broadcast
    required    boolean    body    Whether to broadcast.
  --enabled
    required    boolean    body    Whether a message can be consumed.
  --retry_max_time
    required    integer    body    Maximum number of retries. Value range: 1 to 16.
  --brokers.[N]
    optional    array<string>    body    **Definition**
    List of associated brokers.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --consume_orderly
    optional    boolean    body    **Definition**
    Whether to consume in order.
    **Constraints**
    This parameter is required only for RocketMQ 5.x instances. [Huawei Cloud Stack does not support this parameter.](tag:hcs,hcs_oemout)
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    N/A
  --group_desc
    optional    string    body    **Definition**
    Consumer group description.
    **Constraints**
    N/A
    **Range**
    0–200
    **Default Value**
    N/A
  --name
    optional    string    body    Consumer group whose parameters are to be modified. (The consumer group name cannot be modified.)
```

## Examples

1. Run `hcloud RocketMQ UpdateConsumerGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RocketMQ UpdateConsumerGroup --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "broadcast": true,
    "brokers": [
      {}
    ],
    "consume_orderly": true,
    "enabled": true,
    "group_desc": "value",
    "name": "value",
    "retry_max_time": 1
  },
  "path": {
    "group": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RocketMQ UpdateConsumerGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
