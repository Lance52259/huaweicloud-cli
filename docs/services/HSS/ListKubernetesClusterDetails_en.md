# ListKubernetesClusterDetails

This API is used to query the Kubernetes cluster list.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/kubernetes/clusters`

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
  --load_agent_info
    optional    boolean    query    Whether to load agent information. The default value is false.
  --offset
    optional    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    The default value is **0**.
  --scene
    optional    string    query    The scenario types are as follows:
      -cluster_risk: cluster risk scenario
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListKubernetesClusterDetails --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListKubernetesClusterDetails --skeleton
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
    "load_agent_info": true,
    "offset": 1,
    "scene": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListKubernetesClusterDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  last_update_time
    integer    Updated
  total_num
    integer    Total clusters
  cluster_info_list.[N].id
    string    id
  cluster_info_list.[N].cluster_name
    string    Cluster name
  cluster_info_list.[N].cluster_id
    string    Specifies the cluster ID.
  cluster_info_list.[N].cluster_type
    string    **Definition**
    Cluster type.
    **Constraints**
    N/A
    **Range**
    - **k8s**: native Kubernetes cluster
    - cce: CCE cluster
    - **ali**: Alibaba Cloud cluster
    - **tencent**: Tencent Cloud cluster
    - **azure**: Microsoft Azure Cloud cluster
    - **aws**: AWS Cloud cluster
      - **self_built_hw**: customer-built cluster on Huawei Cloud
    - **self_built_idc**: IDC on-premises cluster
    
    **Default Value**
    N/A
  cluster_info_list.[N].status
    string    **Definition**
    Cluster status.
    **Constraints**
    N/A
    **Range**
      - **Available**: The cluster is running properly.
      - **Unavailable**: The cluster is exhibiting unexpected behavior. Manually delete the cluster or contact the administrator to delete the cluster.
      - **ScalingUp**: Nodes are being added to the cluster.
      - **ScalingDown**: The cluster is being downsized to fewer nodes.
      - **Creating**: The cluster is being created.
      - **Deleting**: The cluster is being deleted.
      - **Upgrading**: The cluster is being upgraded.
      - **Resizing**: Cluster specifications are being changed.
      - **RollingBack**: The cluster is being rolled back.
      - **RollbackFailed**: The cluster fails to be rolled back. In this case, contact the administrator to perform the rollback again.
      - **Empty**: The cluster has no resources.
    
    **Default Value**
    N/A
  cluster_info_list.[N].version
    string    Version
  cluster_info_list.[N].total_nodes_number
    integer    Total number of nodes.
  cluster_info_list.[N].active_nodes_number
    integer    Number of normal nodes
  cluster_info_list.[N].creation_timestamp
    integer    Specifies the creation timestamp.
  cluster_info_list.[N].agent_installed_num
    integer    Number of installed agent nodes in a cluster
  cluster_info_list.[N].agent_install_failed_num
    integer    Number of nodes that fail to be installed in a cluster
  cluster_info_list.[N].agent_not_install_num
    integer    Number of nodes where the agent is not installed in the cluster
  cluster_info_list.[N].agent_ds_install_status
    string    Agent-DS installation status in a cluster. When associating agent information, you need to consider the last_operate_time time. The options are as follows:
      - NotInstall
      - Installed
  cluster_info_list.[N].agent_ds_failed_reason
    string    Operation failure cause.
  cluster_info_list.[N].last_operate_timestamp
    integer    Timestamp of the latest operation, which is the time when the daemonset script is installed. The agent is still being installed within 10 minutes.
  cluster_info_list.[N].last_scan_time
    integer    Timestamp of the last cluster scan
  cluster_info_list.[N].sys_vul_num
    integer    Number of system vulnerabilities in a cluster
  cluster_info_list.[N].app_vul_num
    integer    Number of application vulnerabilities in a cluster
  cluster_info_list.[N].emg_vul_num
    integer    Number of emergency vulnerabilities in a cluster
  cluster_info_list.[N].risk_assess_num
    integer    Number of risk evaluation problems in a cluster
  cluster_info_list.[N].sec_comp_num
    integer    Number of security compliance issues in a cluster
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cluster_info_list": [
    {
      "active_nodes_number": 0,
      "cluster_id": "1aee3ca1-69f0-4390-a7e5-adcf90e4728f",
      "cluster_name": "yescrypt",
      "cluster_type": "self_built_hw",
      "creation_timestamp": 1743575464217,
      "id": "1aee3ca1-69f0-4390-a7e5-adcf90e4728f",
      "status": "Available",
      "total_nodes_number": 0
    }
  ],
  "last_update_time": 1744311874662,
  "total_num": 21
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
