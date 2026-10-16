# DeleteConsumerGroupOffsets

This API is used to delete consumer offset in a specified topic.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `POST /v2/kafka/{{project_id}}/instances/{{instance_id}}/groups/{{group}}/delete-offset`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group
    required    string    path    Consumer group ID.
  --instance_id
    required    string    path    Instance ID.
  --topics.[N]
    optional    array<string>    body    Topic list
```

## Examples

1. Run `hcloud Kafka DeleteConsumerGroupOffsets --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka DeleteConsumerGroupOffsets --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "topics": [
      {}
    ]
  },
  "path": {
    "group": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Kafka DeleteConsumerGroupOffsets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  topics.[N].name
    string    Topic name
  topics.[N].success
    boolean    Whether the consumer offset is deleted.
  topics.[N].error_code
    string    Error code.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "topics": [
    {
      "error_code": "",
      "name": "topic-1",
      "success": true
    },
    {
      "error_code": "",
      "name": "topic-2",
      "success": true
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
