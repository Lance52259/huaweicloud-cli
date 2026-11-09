# ExportContainerList

This API is used to create a container export task.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/container/export-task`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
  --export_size
    optional    integer    query    **Definition**
    Exported records
    **Constraints**
    N/A
    **Range**
    1-100000
    **Default Value**
    100000
  --export_headers.[N].[N]
    required    array<string>    body    **Definition**
    Header information. The list contains two elements. The first is the key of the data in the column, and the second is the header name of the column.
    **Constraints**
    N/A
    **Range**
    Valid key values and their corresponding header names. (The header names can be customized.)
      - **container_id**: container ID
      - **container_name**: container name
      - **image_name**: image name
      - **pod_name**: pod
      - **cluster_name**: cluster
      - cluster_type: cluster type
      - **status**: status
      - **risky**: whether there are security risks
      - **low_risk**: low risk
      - **medium_risk**: medium risk
      - **high_risk**: high risk
      - **fatal_risk**: critical risk
      - **create_time**: creation time
      - **restart_count**: number of restarts
      - **cpu_limit**: CPU limit
      - **memory_limit**: memory limit
    
    **Default Value**
    N/A
  --cluster_container
    optional    boolean    body    **Definition**
    Whether the container is managed by a cluster. Set this parameter to true if only containers in a cluster are exported. Set this parameter to false if only non-cluster containers are exported.
    **Constraints**
    N/A
    **Range**
    The value can be "true" or "false".
    **Default Value**
    N/A
  --cluster_name
    optional    string    body    **Definition**
    Name of the cluster to which the audited source belongs.
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 255 characters.
    **Default Value**
    N/A
  --cluster_type
    optional    string    body    **Definition**
    Cluster type.
    **Constraints**
    N/A
    **Range**
      - **cce**: CCE cluster
      - ali: Alibaba Cloud cluster
    - tencent: Tencent Cloud cluster
      - azure: Microsoft Azure Cloud cluster
      - aws: AWS Cloud cluster
      - **self_built_hw**: customer-built cluster on Huawei Cloud
      - self_built_idc: IDC on-premises cluster
    
    **Default Value**
    N/A
  --container_name
    optional    string    body    **Definition**
    Container name
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 255 characters.
    **Default Value**
    N/A
  --cpu_limit
    optional    string    body    **Definition**
    CPU limit
    **Constraints**
    N/A
    **Range**
    You can enter 0 to 64 characters. The unit is MB, for example, 100 MB.
    **Default Value**
    N/A
  --create_time.end_time
    optional    integer    body    Filtering termination time
  --create_time.start_time
    optional    integer    body    Screening start time
  --image_name
    optional    string    body    **Definition**
    Image name.
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 255 characters.
    **Default Value**
    N/A
  --memory_limit
    optional    string    body    **Definition**
    Memory limit.
    **Constraints**
    N/A
    **Range**
    You can enter 0 to 64 characters. The unit is Mi or Gi, for example, 300 Mi.
    **Default Value**
    N/A
  --pod_name
    optional    string    body    **Definition**
    Pod name
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 512 characters.
    **Default Value**
    N/A
  --risky
    optional    boolean    body    **Definition**
    Check whether there are security risks. If only containers with security risks are to be exported, set this parameter to true. If only containers without security risks are to be exported, set this parameter to false.
    **Constraints**
    N/A
    **Range**
    The value can be "true" or "false".
    **Default Value**
    N/A
  --status
    optional    string    body    **Definition**
    Container status.
    **Constraints**
    N/A
    **Range**
      - **Running**
      - **Waiting**
      - **Terminated**
      - **Isolated**
      - **Paused**
    
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ExportContainerList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ExportContainerList --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cluster_container": true,
    "cluster_name": "default",
    "cluster_type": "cce",
    "container_name": "default",
    "cpu_limit": "100m",
    "create_time": {
      "end_time": 1721287544000,
      "start_time": 1721287534000
    },
    "export_headers": [
      {}
    ],
    "image_name": "default",
    "memory_limit": "300Mi",
    "pod_name": "default",
    "risky": true,
    "status": "Running"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "export_size": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ExportContainerList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    Export task ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "test"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
