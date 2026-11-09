# CreateLogicalClusterPlan

This interface is used to add a scheduled adding or deleting plan for a logical cluster.

- Service: DWS (DWS)
- API Version: v2
- Request: `POST /v1/{{project_id}}/clusters/{{cluster_id}}/logical-cluster-plans`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DWS CreateLogicalClusterPlan --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DWS CreateLogicalClusterPlan --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "actions": [
      {
        "strategy": "string",
        "type": "string"
      }
    ],
    "end_time": 0,
    "logical_cluster_name": "string",
    "main_logical_cluster": "string",
    "node_num": 0,
    "plan_type": "string",
    "start_time": 0,
    "user": "string"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DWS CreateLogicalClusterPlan --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
