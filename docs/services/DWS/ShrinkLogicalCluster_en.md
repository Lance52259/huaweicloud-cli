# ShrinkLogicalCluster

Scale in a logical cluster. Scaling in from a logical cluster and from an elastic pool are supported.

- Service: DWS (DWS)
- API Version: v2
- Request: `POST /v1/{{project_id}}/clusters/{{cluster_id}}/logical-clusters/{{logical_cluster_id}}/shrink`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
  --logical_cluster_id
    required    string    path    **Parameter Description**:
    Logical cluster ID.
     **Constraints**:
    Must be a valid DWS logical cluster ID. 
    **Value Range**: 
    36-digit UUID.
     **Default Value**: 
    N/A.
  --cluster_rings.[N].ring_hosts.[N].back_ip
    optional    string    body    **Parameter Description**:
    Backend IP address.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  --cluster_rings.[N].ring_hosts.[N].cpu_cores
    optional    integer    body    **Parameter Description**:
    Host CPU cores.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  --cluster_rings.[N].ring_hosts.[N].disk_size
    optional    number    body    **Parameter Description**:
    Host disk size.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  --cluster_rings.[N].ring_hosts.[N].host_name
    optional    string    body    **Parameter Description**:
    Host name.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  --cluster_rings.[N].ring_hosts.[N].memory
    optional    number    body    **Parameter Description**:
    Host memory.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  --cluster_rings.[N].un_shrinkable_cluster_ring
    optional    boolean    body    **Parameter Description**:
    Whether scale-in is allowed.
    **Constraints**:
    N/A.
    **Value Range**:
    false|true.
    **Default Value**:
    N/A.
  --mode
    optional    string    body    **Parameter Description**: 
    Scale-in mode.
    **Constraints**: 
    N/A.
    **Value Range**: 
    read-only: Offline mode
    insert: Online mode
    **Default Value**: 
    insert
  --parallel_jobs
    optional    integer    body    **Parameter Description**:
    Redistribution concurrency configuration. 
    **Constraints**: 
    N/A.
    **Value Range**: 
    1~200.
    **Default Value**: 
    4.
  --shrink_node_num
    optional    integer    body    **Parameter Description**:
    Number of scale-in nodes.
    **Constraints**: 
    Either this parameter or the cluster_rings host ring scale-in information can be used. If both are present, the cluster_rings host ring scale-in information takes precedence.
    **Value Range**: 
    N/A.
    **Default Value**: 
    N/A.
```

## Examples

1. Run `hcloud DWS ShrinkLogicalCluster --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DWS ShrinkLogicalCluster --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "cluster_rings": [
      {
        "ring_hosts": [
          {
            "back_ip": "value",
            "cpu_cores": 1,
            "disk_size": 1,
            "host_name": "value",
            "memory": 1
          }
        ],
        "un_shrinkable_cluster_ring": true
      }
    ],
    "mode": "value",
    "parallel_jobs": 1,
    "shrink_node_num": 1
  },
  "path": {
    "cluster_id": "value",
    "logical_cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DWS ShrinkLogicalCluster --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  error_code
    string    Error Code
  error_msg
    string    Error information
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error_code": "DWS.0000",
  "error_msg": null
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
