# ListNodes

This API is used to query the cluster node list.

- Service: MRS (MRS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/clusters/{{cluster_id}}/nodes`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID.
  --internal_ip
    optional    string    query    Internal IP address.
  --limit
    optional    integer    query    Number of records displayed on each page in the returned result. Default value: 10.
  --node_group
    optional    string    query    Name of the node groups to be queried.
  --node_name
    optional    string    query    Node name. Fuzzy search is supported.
  --offset
    optional    integer    query    Offset from which the job list starts to be queried. Default value: 1.
  --query_ecs_detail
    optional    boolean    query    Whether to query ECS details. ECS APIs may be called.
  --query_node_detail
    optional    boolean    query    Whether to query node details. If this parameter is set to **true**, the interface performance may be affected.
  --sort_dir
    optional    string    query    Sorting order. **desc** indicates descending order, and **asc** indicates ascending order.
  --sort_key
    optional    string    query    Sorting key. You can set node names as the key.
```

## Examples

1. Run `hcloud MRS ListNodes/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MRS ListNodes/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "internal_ip": "value",
    "limit": 1,
    "node_group": "value",
    "node_name": "value",
    "offset": 1,
    "query_ecs_detail": true,
    "query_node_detail": true,
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

```bash
hcloud MRS ListNodes/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "node_total": 1,
  "nodes": [
    {
      "billing_type": "on-quantity",
      "deployment_type": "SERVER",
      "node_group_name": "master_node_default_group",
      "node_name": "node-master1QxCW",
      "node_status": "started",
      "node_type": "Master",
      "resource_id": "fc1ed6bb-e3d8-4dc8-8162-ef673bff6b7b",
      "server_info": {
        "cpu_type": "X86",
        "data_volumes": [
          {
            "count": 1,
            "size": 200,
            "type": "SATA"
          }
        ],
        "internal_ip": "192.168.10.142",
        "root_volume": {
          "count": 1,
          "size": 100,
          "type": "SATA"
        },
        "server_id": "3687f50a-cd4e-4c67-8858-5d6555c8834c",
        "server_name": "f28fb043-ecbc-401e-936e-fb321ca8d40a_node_master1QxCW",
        "server_type": "ECS"
      },
      "tags": [
        {
          "key": "1",
          "value": "2"
        }
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
