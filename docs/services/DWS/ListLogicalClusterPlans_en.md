# ListLogicalClusterPlans

This interface is used to query scheduled addition and deletion plans of a logical cluster.

- Service: DWS (DWS)
- API Version: v2
- Request: `GET /v1/{{project_id}}/clusters/{{cluster_id}}/logical-cluster-plans`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID.
```

## Examples

```bash
hcloud DWS ListLogicalClusterPlans --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  plans.[N].id
    string    ID of a logical cluster plan to be added or deleted.
  plans.[N].logical_cluster_name
    string    Logical Cluster Name.
  plans.[N].node_num
    integer    Number of logical cluster nodes.
  plans.[N].plan_type
    string    Indicates the type of the plan for adding or deleting a logical cluster. The value can be once or periodically.
  plans.[N].status
    string    Indicates the status of the logical cluster adding or deletion plan. The value range is (running|waiting|deleted|finished|disabled|failed).
  plans.[N].start_time
    string    Start time of adding or deleting a logical cluster.
  plans.[N].end_time
    string    Indicates the end time of the logical cluster adding or deletion plan.
  plans.[N].update_time
    string    Indicates the time when the logical cluster is added or deleted.
  plans.[N].user
    string    The user bound to the logical cluster adding/deleting plan
  plans.[N].actions.[N].next_fire_time
    string    Action Next Trigger Time.
  plans.[N].actions.[N].failed_reason
    string    Cause of action failure.
  plans.[N].actions.[N].id
    string    Action ID.
  plans.[N].actions.[N].type
    string    Action type. The value can be create or delete.
  plans.[N].actions.[N].strategy
    string    Action periodic Cron expression, for example, "0 0 0? * 3".
  plans.[N].actions.[N].status
    string    Action status. The options are as follows, (running|waiting|deleted|finished|disabled|failed)
  plans.[N].actions.[N].pre_fire_time
    string    Scheduled Last Trigger Time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "plans": [
    {
      "actions": [
        {
          "failed_reason": null,
          "id": "b33f5783-8d9c-4ec6-9249-ccfd9186d105",
          "next_fire_time": null,
          "pre_fire_time": null,
          "strategy": "1740134866526",
          "type": "create"
        }
      ],
      "end_time": "2025-02-21T11:03:38Z",
      "id": "5f70f6ba-4683-4cae-a5e6-3b05a310f6f9",
      "logical_cluster_name": "LC_0221_02",
      "node_num": 3,
      "plan_type": "once",
      "start_time": "2025-02-21T10:47:48Z",
      "status": "finished",
      "update_time": "2025-02-21T11:03:38Z",
      "user": null
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
