# ListK8sPods

This API is used to query the basic pod information list.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/kubernetes/pods`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_name
    optional    string    query    Cluster name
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
  --namespace_name
    optional    string    query    Namespace
  --offset
    optional    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    The default value is **0**.
  --pod_name
    optional    string    query    Pod name
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListK8sPods --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListK8sPods --skeleton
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
    "enterprise_project_id": "value",
    "limit": 1,
    "namespace_name": "value",
    "offset": 1,
    "pod_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListK8sPods --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total number of pods.
  data_list.[N].pod_name
    string    Pod name
  data_list.[N].namespace_name
    string    Name
  data_list.[N].cluster_name
    string    Cluster.
  data_list.[N].node_name
    string    Node name
  data_list.[N].cpu
    string    Used CPU
  data_list.[N].memory
    string    Memory usage
  data_list.[N].cpu_limit
    string    CPU limit
  data_list.[N].memory_limit
    string    Memory Limit
  data_list.[N].node_ip
    string    Node IP address
  data_list.[N].pod_ip
    string    Pod IP
  data_list.[N].status
    string    Pod status. It can be:
    - **Pending**: The pod has been accepted by the Kubernetes system, but no container images have been created.
    - **Running**: The pod has been bound to a node, and all containers have been created.
    - **Succeeded**: All containers in the pod have been terminated and will not be restarted.
    - **Failed**: All containers in the pod have been terminated, and at least one container was terminated due to a fault.
    - **Unknown**: The pod status cannot be obtained, usually because of an error during the communication with the pod server.
  data_list.[N].create_time
    integer    Created At
  data_list.[N].region_id
    string    regionId
  data_list.[N].id
    string    ID
  data_list.[N].cluster_id
    string    Cluster ID
  data_list.[N].cluster_type
    string    Cluster type. Its value can be:
    - **k8s**: native Kubernetes cluster
    - **cce**: CCE cluster
    - **ali**: Alibaba Cloud cluster
    - **tencent**: Tencent Cloud cluster
    - **azure**: Microsoft Azure Cloud cluster
    - **aws**: AWS Cloud cluster
    - **self_built_hw**: customer-built cluster on Huawei Cloud
    - **self_built_idc**: IDC on-premises cluster
  pod_info_list.[N].pod_name
    string    Instance Name
  pod_info_list.[N].namespace_name
    string    Name
  pod_info_list.[N].cluster_name
    string    Cluster.
  pod_info_list.[N].cpu
    string    Used CPU
  pod_info_list.[N].memory
    string    Memory usage
  pod_info_list.[N].cpu_limit
    string    CPU limit
  pod_info_list.[N].memory_limit
    string    Memory Limit
  pod_info_list.[N].pod_ip
    string    Pod IP
  pod_info_list.[N].protect_status
    string    **Definition**
    Protection status.
    **Constraints**
    N/A
    **Range**
    - **closed**: not protected
    - **opened**: The protection is in progress.
    - **protection_exception**: protection exception
    
    **Default Value**
    N/A
  pod_info_list.[N].detect_result
    string    Serverless security check result. The options are as follows:
    - undetected
    - clean: No risk is detected.
    - risk: Risks are detected.
    - scanning
  pod_info_list.[N].status
    string    Pod status. It can be:
    - **Pending**: The pod has been accepted by the Kubernetes system, but no container images have been created.
    - **Running**: The pod has been bound to a node, and all containers have been created.
    - **Succeeded**: All containers in the pod have been terminated and will not be restarted.
    - **Failed**: All containers in the pod have been terminated, and at least one container was terminated due to a fault.
    - **Unknown**: The pod status cannot be obtained, usually because of an error during the communication with the pod server.
  pod_info_list.[N].create_time
    integer    Created At
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "cluster_id": "43411c30-450b-11f0-a624-0255ac1001b7",
      "cluster_name": "hss-baseline-mww",
      "cluster_type": "cce",
      "create_time": 1753227292000,
      "id": "1d72f695-2bce-48b7-8576-c8e427cc08b7",
      "namespace_name": "kube-system",
      "node_ip": "192.168.0.50",
      "node_name": "192.168.0.50",
      "pod_ip": "10.0.2.131",
      "pod_name": "node-problem-controller-667894bc4-nz5xj",
      "region_id": "cn-north-7",
      "status": "Running"
    }
  ],
  "total_num": 107
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
