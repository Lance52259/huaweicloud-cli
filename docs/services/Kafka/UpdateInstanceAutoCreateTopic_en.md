# UpdateInstanceAutoCreateTopic

This API is used to configure automatic topic creation.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/autotopic`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --enable_auto_topic
    required    boolean    body    Whether to enable automatic topic creation.
```

## Examples

```bash
hcloud Kafka UpdateInstanceAutoCreateTopic --cli-profile=profileName --project_id=value --instance_id=value --enable_auto_topic=true
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  enable_auto_topic
    boolean    **Definition**
    Whether to enable automatic topic creation.
    **Range**
    - true: Enable automatic topic creation.
    - false: Disable automatic topic creation.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "enable_auto_topic": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
