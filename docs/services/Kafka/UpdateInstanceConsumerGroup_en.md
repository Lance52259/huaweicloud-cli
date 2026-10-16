# UpdateInstanceConsumerGroup

This API is used to modify a specified consumer group.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `PUT /v2/{{engine}}/{{project_id}}/instances/{{instance_id}}/groups/{{group}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --engine
    required    string    path    Engine.
  --group
    required    string    path    Consumer group ID.
  --instance_id
    required    string    path    Instance ID.
  --group_desc
    optional    string    body    **Definition**
    Consumer group description.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --group_name
    optional    string    body    **Definition**
    Consumer group name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud Kafka UpdateInstanceConsumerGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka UpdateInstanceConsumerGroup --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "group_desc": "value",
    "group_name": "value"
  },
  "path": {
    "engine": "value",
    "group": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Kafka UpdateInstanceConsumerGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
