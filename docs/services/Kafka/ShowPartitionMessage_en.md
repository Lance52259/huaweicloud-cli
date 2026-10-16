# ShowPartitionMessage

This API is used to query a message with a specified offset.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/management/topics/{{topic}}/partitions/{{partition}}/message`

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
  --message_offset
    required    string    query    **Definition**:
    Message offset.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

1. Run `hcloud Kafka ShowPartitionMessage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka ShowPartitionMessage --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "partition": 1,
    "project_id": "value",
    "topic": "value"
  },
  "query": {
    "message_offset": "value"
  }
}
```

```bash
hcloud Kafka ShowPartitionMessage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  message.[N].key
    string    **Definition**:
    Message key.
    **Range**:
    N/A
  message.[N].value
    string    **Definition**:
    Message content.
    **Range**:
    N/A
  message.[N].topic
    string    **Definition**:
    Topic name.
    **Range**:
    N/A
  message.[N].partition
    integer    **Definition**:
    Partition ID.
    **Range**:
    N/A
  message.[N].message_offset
    integer    **Definition**:
    Message offset.
    **Range**:
    N/A
  message.[N].size
    integer    **Definition**:
    Message size, in bytes.
    **Range**:
    N/A
  message.[N].timestamp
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
  "message": [
    {
      "key": null,
      "message_offset": 7,
      "partition": 0,
      "size": 6,
      "timestamp": 1568125036045,
      "topic": "mytest",
      "value": "kasjdf"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
