# ListClusters

This API is used to obtain dedicated resource pools.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/clusters`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_name
    optional    string    query    Cluster name. By default, the cluster name is not filtered.
  --limit
    optional    integer    query    Maximum number of records returned on each page. Default value: **1000**
  --offset
    optional    integer    query    Start page for pagination display. The default value is **0**.
  --order
    optional    string    query    Sorting order. Enums:
    - **asc**: ascending order
    - **desc**: descending order (default value)
  --sort_by
    optional    string    query    Sorting field. Enums:
    - **created_at**: default value
    - **cluster_name**
  --status
    optional    string    query    Cluster status. By default, the status is not filtered.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts ListClusters --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ListClusters --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_name": "value",
    "limit": 1,
    "offset": 1,
    "order": "value",
    "sort_by": "value",
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts ListClusters --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total number of clusters that meet the search criteria when no paging is performed
  count
    integer    Number of clusters in the query result. If **offset** and **limit** are not configured, the values of **count** and **total** are the same.
  clusters.[N].owner
    string    User to which a cluster belongs
  clusters.[N].cluster_name
    string    Cluster name
  clusters.[N].period_num
    integer    Number of subscription periods. This parameter is returned only when the cluster is billed on a yearly/monthly basis.
  clusters.[N].created_at
    integer    Time when a cluster is created, in milliseconds calculated from 1970.1.1 0:0:0 UTC.
  clusters.[N].description
    string    Cluster description
  clusters.[N].project
    string    Project to which a cluster belongs
  clusters.[N].allocatable_memory
    integer    Number of available memory resources
  clusters.[N].cluster_id
    string    Cluster ID
  clusters.[N].nodes.available_count
    integer    Number of available nodes
  clusters.[N].nodes.count
    integer    Number of nodes
  clusters.[N].nodes.specification
    string    Node specifications
  clusters.[N].allocatable_cpu_cores
    number    Number of available CPU cores
  clusters.[N].product_id
    string    Product ID. This parameter is returned only when the cluster is billed on a yearly/monthly basis.
  clusters.[N].allocatable_gpus
    number    Number of available GPUs
  clusters.[N].order_id
    string    Order ID. This parameter is returned only when the cluster is billed on a yearly/monthly basis.
  clusters.[N].period_type
    string    Subscription period, which can be **year** or **month**. This parameter is returned only when the cluster is billed on a yearly/monthly basis.
  clusters.[N].tenant
    string    Tenant to which a cluster belongs
  clusters.[N].status
    string    Cluster status. Options: 
    - **deploying**: The cluster is being deployed.
    - **running**: The cluster is running.
    - **concerning**: An alarm has been reported for the cluster.
    - **abnormal**: The cluster malfunctions.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "clusters": [
    {
      "allocatable_cpu_cores": 5.5,
      "allocatable_gpus": 0.5,
      "allocatable_memory": 4096,
      "cluster_id": "ff808081673fbb3d01673fbb824d0000",
      "cluster_name": "my-cluster",
      "created_at": 1574923077927,
      "description": "",
      "nodes": {
        "available_count": 1,
        "count": 1,
        "specification": "modelarts.vm.cpu.8ud"
      },
      "owner": "owner_id",
      "project": "project_id",
      "status": "running",
      "tenant": "tenant_id"
    }
  ],
  "count": 1,
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
