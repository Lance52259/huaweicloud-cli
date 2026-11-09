# ListTaskResources

This API is used to query the resource list associated with the current task.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/common/tasks/{{task_id}}/resources/batch-query`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --task_id
    required    string    path    Task ID.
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
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    Value range: 10-200
    **Default Value**
    10
  --offset
    optional    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    The default value is **0**.
  --task_type
    required    string    body    Task type. The options are as follows:
      - cluster_scan
      - iac_scan
  --cluster_scan_info.cluster_id
    optional    string    body    Cluster ID.
  --cluster_scan_info.cluster_name
    optional    string    body    Cluster name
  --cluster_scan_info.cluster_type
    optional    string    body    Cluster type. The options are as follows:
    - **cce**: CCE cluster
    - **ali**: Alibaba Cloud cluster
    - **tencent**: Tencent Cloud cluster
    - **azure**: Microsoft Azure Cloud cluster
    - **aws**: AWS Cloud cluster
    - **self_built_hw**: customer-built cluster on Huawei Cloud
    - **self_built_idc**: IDC on-premises cluster
  --cluster_scan_info.scan_status
    optional    string    body    Cluster scanning status. The options are as follows:
      - scanning
      - success: The scanning is successful.
      - failed
  --iac_scan_info.chart_name
    optional    string    body    Chart package name
  --iac_scan_info.file_name
    optional    string    body    File name
  --iac_scan_info.scan_status
    optional    string    body    File scanning status. The options are as follows:
      - scanning
      - success
      - failed
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListTaskResources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListTaskResources --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cluster_scan_info": {
      "cluster_id": "4axxxxf3-6xxc-4xxc-9xx3-099xxxxxx4c2",
      "cluster_name": "my-cluster",
      "cluster_type": "cce",
      "scan_status": "failed"
    },
    "iac_scan_info": {
      "chart_name": "chartName",
      "file_name": "fileName",
      "scan_status": "failed"
    },
    "task_type": "cluster_scan"
  },
  "path": {
    "project_id": "value",
    "task_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListTaskResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Number of resources associated with a task.
  cluster_scan_data_list.[N].cluster_name
    string    Cluster name
  cluster_scan_data_list.[N].cluster_id
    string    Cluster ID
  cluster_scan_data_list.[N].cluster_type
    string    Cluster type. The options are as follows:
    - cce: CCE cluster
    - ali: Alibaba Cloud cluster
    - tencent: Tencent Cloud Cluster
    - azure: Microsoft cloud cluster
    - aws: Amazon cluster
    - self_built_hw: Huawei Cloud self-built cluster
    - self_built_idc: self-built IDC cluster
  cluster_scan_data_list.[N].cluster_version
    string    Version
  cluster_scan_data_list.[N].scan_status
    string    Cluster scanning status. The options are as follows:
      - scanning
      - success
      - failed
  cluster_scan_data_list.[N].start_time
    integer    Time when the cluster scan started.
  cluster_scan_data_list.[N].end_time
    integer    Time when the cluster scan ended.
  cluster_scan_data_list.[N].scan_detail_list.[N].scan_type
    string    Scan item type. The options are as follows:
      - cluster_vul: cluster vulnerability
      - risk_assessment: risk assessment
      - benchmark: security compliance
  cluster_scan_data_list.[N].scan_detail_list.[N].status
    string    Scanning status. The options are as follows:
      - scanning
      - success
      - failed
  cluster_scan_data_list.[N].scan_detail_list.[N].failed_reason
    string    Cause of the scanning failure.
  iac_scan_data_list.[N].file_name
    string    File name
  iac_scan_data_list.[N].file_type
    string    File type. The options are as follows:
    - **dockerfile**: Dockerfile file
    - **k8s_yaml**: Kubernetes YAML file
  iac_scan_data_list.[N].chart_name
    string    Chart Package Name
  iac_scan_data_list.[N].file_id
    string    File ID, which is the unique ID of the file generated by the service.
  iac_scan_data_list.[N].file_size
    integer    File size
  iac_scan_data_list.[N].scan_status
    string    Server scan status. The options are as follows:
      - **scanning**
      - **success**
      - **failed**
  iac_scan_data_list.[N].failed_reason
    string    Cause of the scanning failure.
  iac_scan_data_list.[N].start_time
    integer    Scan start time
  iac_scan_data_list.[N].end_time
    integer    Scan end time
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cluster_scan_data_list": [
    {
      "cluster_id": "4axxxxf3-6xxc-4xxc-9xx3-099xxxxxx4c2",
      "cluster_name": "my-cluster",
      "cluster_type": "cce",
      "cluster_version": "v1.28.2",
      "end_time": 1745311451000,
      "scan_detail_list": [
        {
          "failed_reason": "some error message.",
          "scan_type": "cluster_vul",
          "status": "failed"
        }
      ],
      "scan_status": "failed",
      "start_time": 1745311451000
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
