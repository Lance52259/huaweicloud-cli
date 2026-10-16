# CreateKafkaConsumerGroup

This API is used to create a consumer group.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `POST /v2/{{project_id}}/kafka/instances/{{instance_id}}/group`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --group_name
    required    string    body    Consumer group name.
  --group_desc
    optional    string    body    Consumer group description.
```

## Examples

```bash
hcloud Kafka CreateKafkaConsumerGroup --cli-profile=profileName --project_id=value --instance_id=value --group_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
    string    Creation result.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"success"
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
