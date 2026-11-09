# CheckGrowCluster

Pre-scale-out check for a cluster to identify scale-out failures caused by issues such as insufficient subnets or permissions.

- Service: DWS (DWS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/clusters/{{cluster_id}}/grow-check`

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
  --scale_out.count
    required    integer    body    Number of nodes to be added
  --auto_redistribute
    optional    boolean    body    **Parameter Explanation**:
    Whether to automatically start redistribution after expansion is complete, default is true. If set to false, redistribution will not occur after expansion, and the cluster task information will be in a "pending redistribution" state, preventing other operations.
    **Constraints**:
    Not applicable.
    **Value Range**:
    true: Immediate redistribution after expansion.
    false: No redistribution after expansion, and the cluster task information will be in a "pending redistribution" state.
    **Default Value**:
    true
  --create_node_only
    optional    boolean    body    **Parameter Explanation**:
    Whether to add only idle nodes at present.
    **Constraints**:
    Not applicable.
    **Value Range**:
    true: Add nodes only; if scaling is needed, it must be done separately.
    false: Add nodes and scale the cluster.
    **Default Value**:
    false
  --logical_cluster_name
    optional    string    body    **Parameter Explanation**:
    Name of the logical cluster. This field is required when expanding to a logical cluster.
    **Constraints**:
    Not applicable.
    **Value Range**:
    Not applicable.
    **Default Value**:
    elastic_group
  --mode
    optional    string    body    **Definition**
    Scale-out mode, which can be online or offline. During online scale-out, data can be added, deleted, modified, and queried, and some DDL syntaxes are supported. Errors will be reported for unsupported syntaxes. Online scale-out has less impact on services. In offline mode, services are interrupted for a short period of time and the database is unavailable.
    **Constraints**
    N/A
    **Range**
    - **insert**: online mode
    - **read-only**: offline mode
    
    **Default Value**
    read-only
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
  --waiting_for_killing
    optional    integer    body    **Parameter Explanation**:
    The waiting time for automatic scan and kill tasks.
    **Constraints**:
    Supported only with guestAgent plugin version 8.2.1 or above.
    **Value Range**:
    30~1200
    **Default Value**:
    0, meaning no limit.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DWS CheckGrowCluster --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DWS CheckGrowCluster --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "auto_redistribute": true,
    "create_node_only": true,
    "logical_cluster_name": "string",
    "mode": "string",
    "redis_conf": {
      "parallel_jobs": 0,
      "redis_mode": "string"
    },
    "scale_out": {
      "count": 3,
      "subnet_id": "string"
    },
    "waiting_for_killing": 0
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
hcloud DWS CheckGrowCluster --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.[N].pass
    boolean    **Parameter Description**:
    Whether the check is passed. Passed check items are not displayed by default.
    **Value Range**:
    true/false
  data.[N].reason
    string    **Parameter Description**:
    Description of the reason why the check failed.
    **Value Range**:
    N/A.
  data.[N].required
    boolean    **Parameter Description**:
    Whether it is a required check item.
    **Value Range**:
    - true: Required. Scaling is not allowed when the validation fails, and scaling will fail.
    - false: Optional. Scaling is allowed when the validation fails, and only a prompt is displayed to inform about the risk.
  data.[N].desc
    string    **Parameter Description**:
    Description.
    **Value Range**:
    N/A.
  data.[N].type
    string    **Parameter Description**:
    Category.
    **Value Range**:
    Quota, permissions, version, status
  note.bucket_split_info.current_dn_num
    integer    **Parameter Description**:
    Current number of DN.
    **Value Range**:
    Not applicable.
  note.bucket_split_info.after_scale_out_dn_num
    integer    **Parameter Description**:
    Number of DN after expansion.
    **Value Range**:
    Not applicable.
  note.bucket_split_info.current_bucket_num
    integer    **Parameter Description**:
    The current number of buckets.
    **Value Range**:
    Not applicable.
  note.bucket_split_info.after_scale_out_bucket_num
    integer    **Parameter Description**:
    Number of buckets after expansion.
    **Value Range**:
    Not applicable.
  note.bucket_split_info.is_bucket_split
    boolean    **Parameter Explanation**:
    Whether the expansion involves bucket splitting.
    **Value Range**:
    Not involved.
  note.bucket_split_info.bucket_tilt_rate
    string    **Parameter Explanation**:
    Bucket DN tilt rate, used to measure the imbalance degree of the bucket on the DN node.
    **Value Range**:
    Not applicable.
  note.bucket_split_info.after_scale_out_bucket_tilt_rate
    string    **Parameter Explanation**:
    The skew rate of the bucket DN after expansion, used to measure the imbalance of the bucket on the DN nodes after expansion.
    **Value Range**:
    Not applicable.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "desc": "Subnet IP check",
      "pass": false,
      "reason": "Subnet IP quota exceeded: required 3, used 249 / 251",
      "required": true,
      "type": "Quota"
    }
  ],
  "note": {
    "bucket_split_info": {
      "after_scale_out_bucket_num": 32,
      "after_scale_out_bucket_tilt_rate": "25.00%",
      "after_scale_out_dn_num": 9,
      "bucket_tilt_rate": "16.67%",
      "current_dn_num": 6,
      "is_bucket_split": false
    }
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
