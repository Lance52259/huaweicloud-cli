# ListLogicalClusterTasks

Query logical cluster task information.

- Service: DWS (DWS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/clusters/{{cluster_id}}/logical-clusters/tasks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    **Parameter Description**:
    Cluster ID. For details, see [Obtaining a Cluster ID](dws_02_00068.xml).
    **Constraints**:
    Must be a valid DWS cluster ID.
    **Value Range**:
    36-digit UUID.
    **Default Value**:
    N/A.
  --limit
    optional    integer    query    **Parameter Description**:
    Page size.
    **Constraints**:
    N/A.
    **Value Range**:
    Greater than 0.
    **Default Value**:
    10
  --logical_cluster_name
    optional    string    query    **Parameter Description**:
    Cluster name.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  --offset
    optional    integer    query    **Parameter Description**:
    Pagination offset, starting from 0, page number minus 1.
    **Constraints**:
    N/A.
    **Value Range**:
    Greater than or equal to 0.
    **Default Value**:
    0
  --order
    optional    string    query    **Parameter Description**:
    Sort: ascending/descending.
    **Constraints**:
    N/A.
    **Value Range**:
    ASC: Indicates ascending order.
    DESC: Indicates descending order.
    **Default Value**:
    N/A.
  --order_by
    optional    string    query    **Parameter Description**:
    Sort field.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  --type
    optional    string    query    **Parameter Description**:
    Type.
    **Value Range**:
    - Switch: Convert physical cluster to logical cluster.
    - Create: Create.
    - Expand: Scale out from the elastic pool.
    - Restart: Restart.
    - Delete: Delete.
    - Shrink: Scale in to the elastic pool.
    - Grow: External scale-out
    - Start: Power on
    - Stop: Power off
    - ShrinkElasticGroup: Scale in from the elastic pool.
    - elasticExpand: Automatic elastic scale-out.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DWS ListLogicalClusterTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DWS ListLogicalClusterTasks --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "logical_cluster_name": "value",
    "offset": 1,
    "order": "value",
    "order_by": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DWS ListLogicalClusterTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  logical_cluster_tasks.[N].type
    string    **Parameter Description**:
    Task type.
    **Value Range**:
    N/A.
  logical_cluster_tasks.[N].logical_cluster_name
    string    **Parameter Description**:
    Logical cluster name.
    **Value Range**:
    N/A.
  logical_cluster_tasks.[N].start_time
    string    **Parameter Description**:
    Task start time.
    **Value Range**:
    N/A.
  logical_cluster_tasks.[N].end_time
    string    **Parameter Description**:
    Task end time.
    **Value Range**:
    N/A.
  logical_cluster_tasks.[N].result
    string    **Parameter Description**:
    Task execution result.
    **Value Range**:
    N/A.
  logical_cluster_tasks.[N].log
    string    **Parameter Description**:
    Task execution log.
    **Value Range**:
    N/A.
  count
    integer    **Parameter Description**:
    Total number of logical cluster tasks.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 2,
  "logical_cluster_tasks": [
    {
      "end_time": "2023-06-05T02:11:50Z",
      "log": "Expand from outside success",
      "logical_cluster_name": "elastic_group",
      "result": "success",
      "start_time": "2023-06-05T01:58:43Z",
      "type": "Grow"
    },
    {
      "end_time": "2023-06-21T08:36:14Z",
      "log": "list index out of range\\nChecking whether the reentry command is consistent with the previous command.",
      "logical_cluster_name": "test_logical",
      "result": "failed",
      "start_time": "2023-06-21T08:35:58Z",
      "type": "Create"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
