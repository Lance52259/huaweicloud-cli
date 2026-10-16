# ListInstanceConsumerGroups

This API is used to query all consumer groups.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/groups`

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
  --group
    optional    string    query    **Definition**:
    Filtering consumer group names that contain specific keywords.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --limit
    optional    string    query    **Definition**:
    Maximum number of consumer group IDs returned in a query.
    **Constraints**:
    N/A
    **Range**:
    1–50
    **Default Value**:
    10.
  --offset
    optional    string    query    **Definition**:
    Offset.
    **Constraints**:
    N/A
    **Range**:
    ≥ 0
    **Default Value**:
    N/A
```

## Examples

1. Run `hcloud Kafka ListInstanceConsumerGroups --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka ListInstanceConsumerGroups --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "group": "value",
    "limit": "value",
    "offset": "value"
  }
}
```

```bash
hcloud Kafka ListInstanceConsumerGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  groups.[N].createdAt
    integer    **Definition**:
    Creation time.
    **Range**:
    N/A
  groups.[N].group_id
    string    **Definition**:
    Consumer group ID.
    **Range**:
    N/A
  groups.[N].state
    string    **Definition**:
    Consumer group status.
    **Range**:
    - **DEAD**: The consumer group has no members and no metadata.
    - **EMPTY**: The consumer group has metadata but has no members.
    - **PREPARING_REBALANCE**: The consumer group is to be rebalanced.
    - **COMPLETING_REBALANCE**: All members have joined the group.
    - **STABLE**: Members in the consumer group can consume messages normally.
  groups.[N].coordinator_id
    integer    **Definition**:
    Coordinator ID.
    **Range**:
    N/A
  groups.[N].group_desc
    string    **Definition**:
    Description of the consumer group.
    **Range**:
    N/A
  groups.[N].lag
    integer    **Definition**:
    Number of accumulated messages.
    **Range**:
    N/A
  total
    integer    **Definition**:
    Total number of consumer groups.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "groups": [
    {
      "coordinator_id": 1,
      "createdAt": 1691401194847,
      "group_desc": null,
      "group_id": "consumer-1",
      "lag": 0,
      "state": "EMPTY"
    },
    {
      "coordinator_id": 2,
      "createdAt": 1691401194960,
      "group_desc": null,
      "group_id": "consumer-2",
      "lag": 0,
      "state": "STABLE"
    },
    {
      "coordinator_id": 3,
      "createdAt": 1691401207309,
      "group_desc": null,
      "group_id": "consumer-3",
      "lag": 0,
      "state": "STABLE"
    }
  ],
  "total": 3
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
