# UpdateShrinkCluster

This API is used to remove instances of different types and reduce instance storage capacity in a cluster.

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/extend/{{project_id}}/clusters/{{cluster_id}}/role/shrink`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster you want to scale in.
  --shrink.[N].reducedNodeNum
    required    integer    body    Number of nodes you want to remove from a cluster.
    
    - After the scale-in, there has to be at least one node in each AZ under each node type.
    
    - In a cross-AZ cluster, the difference between the numbers of the same type nodes in different AZs cannot exceed 1.
    
    - For a cluster without master nodes, the number of removed data nodes (including cold data nodes and other types of nodes) in a scale-in must be fewer than half of the original data node number, and the number of remaining data nodes after a scale-in must be greater than the maximum number of index replicas.
    
    For a cluster with master nodes, the number of removed master nodes in a scale-in must be fewer than half of the original master node number. After scale-in, there has to be an odd number of master nodes, and there has to be at least three of them.
  --shrink.[N].type
    required    string    body    Node type.
    - **ess**: data node
    - **ess-cold**: cold data node
    - **ess-client**: client node
    - **ess-master**: master node
  --agency_name
    optional    string    body    Delegate Name, delegate to CSS service, allowing CSS to invoke your other cloud services.
  --cluster_load_check
    optional    boolean    body    Is it necessary to check the cluster load?
  --operation_type
    optional    string    body    Operation type.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CSS UpdateShrinkCluster/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS UpdateShrinkCluster/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "agency_name": "string",
    "cluster_load_check": true,
    "operation_type": "string",
    "shrink": [
      {
        "reducedNodeNum": 1,
        "type": "string"
      }
    ]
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
hcloud CSS UpdateShrinkCluster/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
