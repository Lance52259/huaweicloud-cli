# ListWorkloads

This API is used to obtain the job list in a specified dedicated resource pool. This API is used when you need to obtain details about a dedicated resource pool, such as resource usage, job status, or resource allocation. Before using this API, ensure that the dedicated resource pool exists and you have the required permissions (such as administrator permissions or resource management permissions). After the API is called, the system returns the job list of the dedicated resource pool, including the job ID, name, status, and resource usage. If the dedicated resource pool does not exist, the user does not have the operation permission, or the resource pool is unavailable, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/pools/{{pool_name}}/workloads`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pool_name
    required    string    path    **Definition**: Resource pool ID. The value is obtained from the **metadata.name** field in the resource pool details.
    **Constraints**: N/A
    **Range*: The value can contain 36 to 63 characters. It must start with a lowercase letter and cannot end with a hyphen (-). Digits and hyphens (-) are allowed.
    **Default Value**: N/A
  --ascend
    optional    boolean    query    **Definition**: Whether jobs in a resource pool to be queried are sorted in ascending order
    **Constraints**: This parameter must be used with the sort query parameter.
    **Range**: The options are as follows:
    - **true**: in ascending order
    - **false**: in descending order
    **Default Value**: **false**
  --hostip
    optional    array<string>    query    **Description**: Node IP address, which is used to filter workloads running on the node. Multiple IP addresses are supported. Separate the parameters or IP addresses with commas (,).
    **Constraints**: If this parameter is specified, pagination is not supported (**limit** and **offset** will be ignored).
    **Range**: N/A
    **Default Value**: N/A
  --limit
    optional    integer    query    **Definition**: Number of resources returned in a single pagination query
    **Constraints**: N/A
    **Range**: 0 to 500
    **Default Value**: **500**
  --offset
    optional    string    query    **Definition**: Offset of pagination query
    **Constraints**: N/A
    **Range**: 0 to 2147483647
    **Default Value**: **0**
  --sort
    optional    string    query    **Definition**: Sorting criteria for querying jobs in a resource pool
    **Constraints**: N/A
    **Range**: The options are as follows:
    - **create_time**: Sort jobs by creation time.
    **Default Value**: N/A
  --status
    optional    string    query    **Definition**: Job statuses based on which the resource pool job list is queried
    **Constraints**: N/A
    **Range**: The options are as follows:
    - **Queue**: jobs in the queue
    - **Pending**: pending jobs
    - **Abnormal**: abnormal jobs
    - **Terminating**: jobs being terminated
    - **Creating**: jobs being created
    - **Running**: running jobs
    - **Completed**: completed jobs
    - **Terminated**: terminated jobs
    - **Failed**: jobs that fail to be executed
    **Default Value**: N/A
  --type
    optional    string    query    **Definition**: Job types based on which the resource pool job list is queried
    **Constraints**: N/A
    **Range**: The options are as follows:
    - **train**: training job
    - **infer**: inference service
    - **notebook**: notebook job
    - **x-infer**: new inference job
    **Default Value**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts ListWorkloads --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ListWorkloads --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "pool_name": "value",
    "project_id": "value"
  },
  "query": {
    "ascend": true,
    "hostip": [
      "value1"
    ],
    "limit": 1,
    "offset": "value",
    "sort": "value",
    "status": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts ListWorkloads --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  apiVersion
    string    **Definition**: API version of the resource
    **Range**: The options are as follows:
    - **v1**: The current resource version is v1.
  kind
    string    **Definition**: Resource type
    **Range**: The options are as follows:
    - **WorkloadList**: Job list
  items.[N].apiVersion
    string    **Definition**: API version of the resource
    **Range**: The options are as follows:
    - **v1**: The current resource version is v1.
  items.[N].kind
    string    **Definition**: Resource type
    **Range**: The options are as follows:
    - **Workload**: Resource pool job
  items.[N].type
    string    **Definition**: Service type of a job in the resource pool.
    **Range**:
    - **train**: Training job
    - **infer**: Inference service
    - **notebook**: Notebook job
    - **x-infer**: New-version inference job
  items.[N].namespace
    string    **Definition**: Namespace to which a job in a cluster belongs
    **Range**: N/A
  items.[N].name
    string    **Definition**: Job name
    **Range**: N/A
  items.[N].jobName
    string    **Definition**: Name of the upper-layer service to which a job belongs
    **Range**: N/A
  items.[N].uid
    string    **Definition**: Job ID
    **Range**: N/A
  items.[N].jobUUID
    string    **Definition**: ID of the upper-layer service to which a job belongs
    **Range**: N/A
  items.[N].flavor
    string    **Definition**: Resource specifications of a job
    **Range**: N/A
  items.[N].status
    string    **Definition**: Job status.
    **Range**: N/A
  items.[N].userName
    string    **Definition**: Job creator.
    **Range**: N/A
  items.[N].resourceRequirement.cpu
    string    **Definition**: CPU resources used for job running
    **Range**: N/A
  items.[N].resourceRequirement.memory
    string    **Definition**: Memory resources used for job running
    **Range**: N/A
  items.[N].resourceRequirement.nvidia.com/gpu
    string    **Definition**: GPU resources used for job running
    **Range**: N/A
  items.[N].resourceRequirement.huawei.com/ascend-310
    string    **Definition**: snt3 NPU resources used for job running
    **Range**: N/A
  items.[N].resourceRequirement.huawei.com/ascend-1980
    string    **Definition**: snt9 NPU resources used for job running
    **Range**: N/A
  items.[N].priority
    string    **Definition**: Job priority
    **Range**: N/A
  items.[N].runningDuration
    integer    **Definition**: Duration of job running, in seconds
    **Range**: N/A
  items.[N].pendingDuration
    integer    **Definition**: Queue time of a job, in seconds
    **Range**: N/A
  items.[N].pendingPosition
    integer    **Definition**: Position of a job in the queue
    **Range**: N/A
  items.[N].createTime
    integer    **Definition**: Unix timestamp of the job creation, in milliseconds
    **Range**: N/A
  items.[N].gvk
    string    **Definition**: Kubernetes resource type, group, and version of a job
    **Range**: N/A
  items.[N].hostIps
    string    **Definition**: IP addresses of the nodes where a job is running. The values are separated with commas (,).
    **Range**: N/A
  items.[N].nodes.[N].hostIp
    string    **Definition**: IP address of the node where a job runs
    **Range**: N/A
  items.[N].nodes.[N].npuTopologyPlacement
    string    **Definition**: Topology of the NPU card resource usage. The value is a 16-bit binary number, where the first bit from the right indicates card 1. 1 indicates occupied, and 0 indicates idle. For example, if cards 1 and 15 are occupied in a 16-card model, the value is **0100000000000001**. If cards 1 and 7 are occupied in an 8-card model, the returned value is **0000000001000001**.
    **Range**: N/A
  items.[N].nodes.[N].resourceRequirement.cpu
    string    **Definition**: CPU resources used for job running.
    **Range**: N/A
  items.[N].nodes.[N].resourceRequirement.memory
    string    **Definition**: Memory resources used for job running.
    **Range**: N/A
  items.[N].nodes.[N].resourceRequirement.nvidia.com/gpu
    string    **Definition**: GPU resources used for job running.
    **Range**: N/A
  items.[N].nodes.[N].resourceRequirement.huawei.com/ascend-310
    string    **Definition**: snt3 NPU resources used for job running.
    **Range**: N/A
  items.[N].nodes.[N].resourceRequirement.huawei.com/ascend-1980
    string    **Definition**: snt9 NPU resources used for job running.
    **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "v1",
  "items": [
    {
      "apiVersion": "v1",
      "createTime": 1733152598000,
      "gvk": "batch.volcano.sh/v1alpha1, Kind=Job",
      "hostIps": "192.168.81.93,192.168.73.217",
      "jobName": "DI-job-202412022313-hlyh5",
      "jobUUID": "19d05662-0f87-43c7-8426-1ccf4b30179b",
      "kind": "Workload",
      "name": "ma-job-19d05662-0f87-43c7-8426-1ccf4b30179b",
      "namespace": "os-pool-train-dSnt9b-memarts1-1ccf4b30179b",
      "nodes": [
        {
          "hostIp": "192.168.81.93",
          "npuTopologyPlacement": "0x00ff",
          "resourceRequirement": {
            "cpu": "180 Cores",
            "huawei.com/ascend-1980": "8",
            "memory": "1.18 TiB"
          }
        },
        {
          "hostIp": "192.168.73.217",
          "npuTopologyPlacement": "0x00ff",
          "resourceRequirement": {
            "cpu": "180 Cores",
            "huawei.com/ascend-1980": "8",
            "memory": "1.18 TiB"
          }
        }
      ],
      "pendingPosition": -1,
      "priority": "1",
      "resourceRequirement": {
        "cpu": "360 Cores",
        "memory": "2.36 TiB"
      },
      "runningDuration": 1857065,
      "status": "Running",
      "type": "train",
      "uid": "837ad51b-7c39-41f7-82e9-ea904cbb8ed6"
    }
  ],
  "kind": "WorkloadList"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "ModelArts.50004000",
  "error_msg": "Bad request."
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "ModelArts.50015001",
  "error_msg": "Pool {name} not found."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
