# ResizeClusterWithExistedNodes

Scale out from idle nodes.

- Service: DWS (DWS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/clusters/{{cluster_id}}/resize-with-existed-nodes`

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
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  --expand_with_existed_node
    required    boolean    body    **Parameter Description**:
    Whether to use already added idle nodes for scale-out.
    **Constraints**:
    N/A.
    **Value Range**:
    true: Use idle nodes for scale-out
    false: Do not use idle nodes for scale-out
    **Default Value**:
    false
  --scale_out.count
    required    integer    body    Number of nodes to be added
  --auto_redistribute
    optional    boolean    body    **Parameter Description**:
    Whether to automatically start redistribution after scale-out. Default is true.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    true
  --force_backup
    optional    boolean    body    **Parameter Description**:
    Whether to force backup.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  --logical_cluster_name
    optional    string    body    **Parameter Description**:
    Logical cluster name.
    **Constraints**:
    N/A.
    **Value Range**:
    This field is left blank in non-logical-cluster mode. In logical cluster mode, the default value is elastic_group if not specified.
    **Default Value**:
    elastic_group
  --mode
    optional    string    body    **Parameter Description**:
    Scale-out mode. If not specified, the default is offline read-only.
    **Constraints**:
    The online mode is not supported by most earlier cluster versions. Contact O&M personnel for confirmation before using it.
    **Value Range**:
    read-only: Offline mode
    insert: Online mode
    **Default Value**:
    N/A.
  --redis_conf.parallel_jobs
    optional    integer    body    *Parameter Explanation**:
    Number of parallel jobs, default 4.
    **Constraints**:
    Not applicable.
    **Value Range**:
    1~200
    **Default Value**:
    4
  --redis_conf.redis_mode
    optional    string    body    *Parameter Explanation**:
    Redistribution mode, different modes have different impacts on the business. It is recommended to contact operations staff for evaluation before modifying.
    **Constraints**:
    Must be a valid DWS cluster ID.
    **Value Range**:
    offLine: offline mode.
    onLine: online mode.
    **Default Value**:
    offLine
  --scale_out.subnet_id
    optional    string    body    Subnet ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DWS ResizeClusterWithExistedNodes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DWS ResizeClusterWithExistedNodes --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "auto_redistribute": true,
    "expand_with_existed_node": true,
    "force_backup": true,
    "logical_cluster_name": "string",
    "mode": "string",
    "redis_conf": {
      "parallel_jobs": 0,
      "redis_mode": "string"
    },
    "scale_out": {
      "count": 3,
      "subnet_id": "string"
    }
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
hcloud DWS ResizeClusterWithExistedNodes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    object    Empty response for successful requests.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
