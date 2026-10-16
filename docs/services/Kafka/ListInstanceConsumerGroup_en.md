# ListInstanceConsumerGroup

This API is used to query a specified consumer group.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `GET /v2/{{engine}}/{{project_id}}/instances/{{instance_id}}/groups/{{group}}`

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
    required    string    path    Filter query by consumer group name.
  --instance_id
    required    string    path    Instance ID.
```

## Examples

```bash
hcloud Kafka ListInstanceConsumerGroup --cli-profile=profileName --project_id=value --engine=value --group=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  group.state
    string    **Definition**:
    Consumer group status.
    **Range**:
    - **DEAD**: The consumer group has no members and no metadata.
    - **EMPTY**: The consumer group has metadata but has no members.
    - **PREPARING_REBALANCE**: The consumer group is to be rebalanced.
    - **COMPLETING_REBALANCE**: All members have joined the group.
    - **STABLE**: Members in the consumer group can consume messages normally.
  group.createdAt
    integer    **Definition**
    Creation time.
    **Range**
    N/A
  group.group_id
    string    **Definition**
    Consumer group name.
    **Range**
    N/A
  group.coordinator_id
    integer    **Definition**
    Coordinator ID.
    **Range**
    N/A
  group.assignment_strategy
    string    **Definition**
    Partition assignment policy.
    **Range**
    N/A
  group.group_desc
    string    **Definition**
    Consumer group description.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "group": {
    "assignment_strategy": "",
    "coordinator_id": 0,
    "createdAt": 1765333498068,
    "group_desc": "wefewf",
    "group_id": "test-consumer-group",
    "state": "EMPTY"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
