# ShowQuotas

This API is used to query the maximum number of instances that a tenant can create, the number of created instances, and the maximum number of tags that can be created for each instance.

- Service: RocketMQ (RocketMQ)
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
    optional    string    query    **Definition**
    Whether a tag quota flag is included.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    true
  --onlyQuota
    optional    string    query    **Definition**
    Queries a specified quota engine.
    **Constraints**
    N/A
    **Range**
    - **reliability**: RocketMQ message engine alias.
    - **kafka**: Kafka message engine alias.
    **Default Value**
    N/A
```

## Examples

```bash
hcloud RocketMQ ShowQuotas --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  quotas.resources.[N].type
    string    **Definition**
    Supports[ rabbitmqInstance,](tag:ctc,hws_eu,ocb,g42,hk_g42,tm,sbc,hk_sbc,cmcc,hk_tm,fcs,ax,srg) kafkaInstance, rocketmqInstance, and tags.
    [- **rabbitmqInstance**: RabbitMQ instance quotas](tag:ctc,hws_eu,ocb,g42,hk_g42,tm,sbc,hk_sbc,cmcc,hk_tm,fcs,ax,srg)
    - **kafkaInstance**: Kafka instance quotas
    - **rocketmqInstance**: RocketMQ instance quotas
    - **tags**: Tag quotas
    - **kafkaInstancePublic**: Kafka public network quotas (deprecated).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  quotas.resources.[N].quota
    integer    **Definition**
    The maximum number of instances that a tenant can create, or the maximum number of tags that can be created for each instance.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  quotas.resources.[N].used
    integer    **Definition**
    Number of created instances.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "quotas": {
    "resources": [
      {
        "quota": 0,
        "type": "string",
        "used": 0
      }
    ]
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
