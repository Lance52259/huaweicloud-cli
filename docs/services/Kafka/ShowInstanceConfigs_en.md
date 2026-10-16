# ShowInstanceConfigs

This API is used to obtain instance configurations.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/configs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
```

## Examples

```bash
hcloud Kafka ShowInstanceConfigs --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  kafka_configs.[N].name
    string    Configuration name.
  kafka_configs.[N].valid_values
    string    Valid value.
  kafka_configs.[N].default_value
    string    Default value.
  kafka_configs.[N].config_type
    string    **Definition**
    Configuration type.
    **Range**
    - **dynamic**
    - **static**
  kafka_configs.[N].value
    string    Current value.
  kafka_configs.[N].value_type
    string    **Definition**
    Value type.
    **Range**
    - **string**
    - **integer**
    - **enum**
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "kafka_configs": [
    {
      "config_type": "dynamic",
      "default_value": "1",
      "name": "min.insync.replicas",
      "valid_values": "1~3",
      "value": "1",
      "value_type": "integer"
    },
    {
      "config_type": "dynamic",
      "default_value": "10485760",
      "name": "message.max.bytes",
      "valid_values": "0~10485760",
      "value": "10485760",
      "value_type": "integer"
    },
    {
      "config_type": "dynamic",
      "default_value": "true",
      "name": "auto.create.groups.enable",
      "valid_values": "true,false",
      "value": "true",
      "value_type": "enum"
    },
    {
      "config_type": "static",
      "default_value": "600000",
      "name": "connections.max.idle.ms",
      "valid_values": "5000~600000",
      "value": "600000",
      "value_type": "integer"
    },
    {
      "config_type": "static",
      "default_value": "72",
      "name": "log.retention.hours",
      "valid_values": "1~168",
      "value": "72",
      "value_type": "integer"
    },
    {
      "config_type": "dynamic",
      "default_value": "1000",
      "name": "max.connections.per.ip",
      "valid_values": "100~20000",
      "value": "1000",
      "value_type": "integer"
    },
    {
      "config_type": "static",
      "default_value": "1800000",
      "name": "group.max.session.timeout.ms",
      "valid_values": "6000~1800000",
      "value": "1800000",
      "value_type": "integer"
    },
    {
      "config_type": "dynamic",
      "default_value": "false",
      "name": "unclean.leader.election.enable",
      "valid_values": "true,false",
      "value": "false",
      "value_type": "enum"
    },
    {
      "config_type": "static",
      "default_value": "3",
      "name": "default.replication.factor",
      "valid_values": "1~3",
      "value": "3",
      "value_type": "integer"
    },
    {
      "config_type": "dynamic",
      "default_value": "20160",
      "name": "offsets.retention.minutes",
      "valid_values": "1440~30240",
      "value": "20160",
      "value_type": "integer"
    },
    {
      "config_type": "static",
      "default_value": "3",
      "name": "num.partitions",
      "valid_values": "1~200",
      "value": "3",
      "value_type": "integer"
    },
    {
      "config_type": "static",
      "default_value": "6000",
      "name": "group.min.session.timeout.ms",
      "valid_values": "6000~300000",
      "value": "6000",
      "value_type": "integer"
    },
    {
      "config_type": "static",
      "default_value": "true",
      "name": "allow.everyone.if.no.acl.found",
      "valid_values": "true,false",
      "value": "true",
      "value_type": "enum"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
