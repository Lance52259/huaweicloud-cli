# ShowGroups

This API is used to query consumer group details.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/management/groups/{{group}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group
    required    string    path    **Definition**:
    Consumer group name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --instance_id
    required    string    path    **Definition**:
    Instance ID. You can call the API for querying all instances to obtain the instance ID. The instance ID is in the response body.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

```bash
hcloud Kafka ShowGroups --cli-profile=profileName --project_id=value --group=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  group.group_id
    string    **Definition**:
    Consumer group name.
    **Range**:
    N/A
  group.state
    string    **Definition**:
    Consumer group status.
    **Range**:
    - **Dead**: The consumer group has no members and no metadata.
    - **Empty**: The consumer group has metadata but has no members.
    - **PreparingRebalance**: The consumer group is to be rebalanced.
    - **CompletingRebalance**: All members have joined the group.
    - **Stable**: Members in the consumer group can consume messages normally.
  group.coordinator_id
    integer    **Definition**:
    Coordinator ID.
    **Range**:
    N/A
  group.members.[N].host
    string    **Definition**:
    Consumer address of a consumer group.
    **Range**:
    N/A
  group.members.[N].assignment.[N].topic
    string    **Definition**:
    Topic name.
    **Range**:
    N/A
  group.members.[N].assignment.[N].partitions.[N]
    array<integer>    **Definition**:
    Partition.
    **Range**:
    N/A
  group.members.[N].member_id
    string    **Definition**:
    Consumer ID of a consumer group.
    **Range**:
    N/A
  group.members.[N].client_id
    string    **Definition**:
    Client ID.
    **Range**:
    N/A
  group.group_message_offsets.[N].partition
    integer    **Definition**:
    Partition ID.
    **Range**:
    N/A
  group.group_message_offsets.[N].lag
    integer    **Definition**:
    Number of remaining messages that can be consumed, that is, the number of accumulated messages.
    **Range**:
    N/A
  group.group_message_offsets.[N].topic
    string    **Definition**:
    Topic name.
    **Range**:
    N/A
  group.group_message_offsets.[N].message_current_offset
    integer    **Definition**:
    Current consumer offset.
    **Range**:
    N/A
  group.group_message_offsets.[N].message_log_end_offset
    integer    **Definition**:
    Log end offset (LEO).
    **Range**:
    N/A
  group.assignment_strategy
    string    **Definition**:
    Partition assignment policy.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "group": {
    "assignment_strategy": "range",
    "coordinator_id": 2,
    "group_id": "test-consumer-group",
    "group_message_offsets": [],
    "members": [
      {
        "assignment": [],
        "client_id": "",
        "host": "",
        "member_id": ""
      }
    ],
    "state": "STABLE"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
