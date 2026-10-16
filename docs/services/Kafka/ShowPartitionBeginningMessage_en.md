# ShowPartitionBeginningMessage

This API is used to query the offset of the earliest message in a partition.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/management/topics/{{topic}}/partitions/{{partition}}/beginning-message`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**:
    Instance ID. You can call the API for querying all instances to obtain the instance ID. The instance ID is in the response body.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --partition
    required    integer    path    **Definition**:
    Partition ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --topic
    required    string    path    **Definition**:
    Topic name.
    **Constraints**:
    A topic name must start with a letter and can only contain letters, hyphens (-), underscores (_), and digits.
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

```bash
hcloud Kafka ShowPartitionBeginningMessage --cli-profile=profileName --project_id=value --instance_id=value --partition=1 --topic=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  topic
    string    **Definition**:
    Topic name.
    **Range**:
    N/A
  partition
    integer    **Definition**:
    Partition ID.
    **Range**:
    N/A
  offset
    integer    **Definition**:
    Message offset.
    **Range**:
    N/A
  timestamp
    integer    **Definition**:
    Message production time.
    The value is a Unix timestamp. The unit is millisecond.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "offset": 9,
  "partition": 0,
  "timestamp": 1568125039164,
  "topic": "mytest"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
