# CreateLogicalClusterPlan

This interface is used to add a scheduled adding or deleting plan for a logical cluster.

- Service: DWS (DWS)
- API Version: v2
- Request: `POST /v1/{{project_id}}/clusters/{{cluster_id}}/logical-cluster-plans`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID.
  --actions.[N].type
    required    string    body    Action type of a scheduled addition or deletion plan. The options are create and delete.
  --plan_type
    required    string    body    Plan type. The options are as follows, (once|periodicity)
  --actions.[N].strategy
    optional    string    body    Cron policy expression for periodically adding or deleting a plan. Example, "0 0 0? * 3".
  --end_time
    optional    integer    body    Indicates the end time of the scheduled logical cluster addition or deletion plan, in timestamp format.
  --logical_cluster_name
    optional    string    body    Logical Cluster Name
  --main_logical_cluster
    optional    string    body    Primary logical cluster to which a logical cluster is bound. If a user is bound, the primary logical cluster cannot be bound.
  --node_num
    optional    integer    body    Number of logical cluster nodes.
  --start_time
    optional    integer    body    Start time of the scheduled logical cluster adding/deleting plan, in timestamp format.
  --user
    optional    string    body    Indicates the user bound to the logical cluster. If the user is bound to the primary logical cluster, the user cannot be bound to the user.
```

## Examples

1. Run `hcloud DWS CreateLogicalClusterPlan --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DWS CreateLogicalClusterPlan --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "actions": [
      {
        "strategy": "value",
        "type": "value"
      }
    ],
    "end_time": 1,
    "logical_cluster_name": "value",
    "main_logical_cluster": "value",
    "node_num": 1,
    "plan_type": "value",
    "start_time": 1,
    "user": "value"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DWS CreateLogicalClusterPlan --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  plan_id
    string    Logical cluster adding/deleting plan ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "plan_id": "03eaf309-2d91-4b28-a93c-0a45980d3192"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
