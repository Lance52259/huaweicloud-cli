# UpdateInstanceTopic

This API is used to modify topics of a Kafka instance.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/instances/{{instance_id}}/topics`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --topics.[N].id
    optional    string    body    **Definition**
    Topic name, which cannot be modified.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --topics.[N].new_partition_brokers.[N]
    optional    array<integer>    body    **Definition**
    Broker list specified when partitions are added.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --topics.[N].new_partition_numbers
    optional    integer    body    **Definition**
    Number of partitions.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --topics.[N].retention_time
    optional    integer    body    **Definition**
    Aging time in hour.
    **Constraints**
    N/A
    **Range**
    0–720
    **Default Value**
    N/A
  --topics.[N].sync_message_flush
    optional    boolean    body    **Definition**
    Whether synchronous flushing is enabled.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    N/A
  --topics.[N].sync_replication
    optional    boolean    body    **Definition**
    Whether synchronous replication is enabled.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    N/A
  --topics.[N].topic_desc
    optional    string    body    **Definition**
    Topic description.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --topics.[N].topic_other_configs.[N].name
    optional    string    body    **Definition**
    Configuration name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --topics.[N].topic_other_configs.[N].value
    optional    string    body    **Definition**
    Configuration value.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud Kafka UpdateInstanceTopic --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka UpdateInstanceTopic --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "topics": [
      {
        "id": "value",
        "new_partition_brokers": [
          {}
        ],
        "new_partition_numbers": 1,
        "retention_time": 1,
        "sync_message_flush": true,
        "sync_replication": true,
        "topic_desc": "value",
        "topic_other_configs": [
          {
            "name": "value",
            "value": "value"
          }
        ]
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Kafka UpdateInstanceTopic --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
