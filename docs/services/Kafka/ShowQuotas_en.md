# ShowQuotas

This API is used to query the maximum number of instances that a tenant can create, the number of created instances, and the maximum number of tags that can be created for each instance.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `GET /v2/{{project_id}}/quotas`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --includeTagsQuota
    optional    string    query    Whether a tag quota is included.
```

## Examples

```bash
hcloud Kafka ShowQuotas --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  quotas.resources.[N].type
    string    Quota types.
      - **rabbitmqInstance**: RabbitMQ instance quotas
      - **kafkaInstance**: Kafka instance quotas
      - **rocketmqInstance**: RocketMQ instance quotas
      - **tags**: Tag quotas
  quotas.resources.[N].quota
    integer    The maximum number of instances that a tenant can create, or the maximum number of tags that can be created for each instance.
  quotas.resources.[N].used
    integer    Number of created instances.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "quotas": {
    "resources": [
      {
        "quota": 100,
        "type": "rabbitmqInstance",
        "used": 3
      },
      {
        "quota": 100,
        "type": "kafkaInstance",
        "used": 17
      },
      {
        "quota": 100,
        "type": "rocketmqInstance",
        "used": 17
      },
      {
        "quota": 20,
        "type": "tags"
      }
    ]
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
