# ListAgentDaemonsetInfo

This API is used to obtain the cluster daemonset list.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/container/kubernetes/clusters/daemonsets`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    optional    string    header    **Definition**
    Region ID, which is used to query assets in the required region. For details about how to obtain a region ID, see [Obtaining a Region ID](hss_02_0026.xml).
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --access_status
    optional    boolean    query    **Definition**
    Cluster access status. The value **true** indicates that the cluster has been accessed, and the value **false** indicates that the cluster has not been accessed.
    **Constraints**
    N/A
    **Range**
    - **true**: connected
    - **false**: not connected
    
    **Default Value**
    N/A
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
  --show_cluster_log_status
    optional    boolean    query    **Definition**
    Whether to display the access status of cluster logs in the query result
    **Constraints**
    N/A
    **Range**
    - **true**: Credentials are allowed.
    - **false**: no.
    
    **Default Value**
    false
  --type
    optional    string    query    **Definition**
    Cluster type.
    **Constraints**
    N/A
    **Range**
    - **cce**: CCE cluster
    - **ali**: Alibaba Cloud cluster
    - **tencent**: Tencent Cloud cluster
    - **azure**: Microsoft Azure Cloud cluster
    - **aws**: AWS Cloud cluster
    - **self_built_hw**: customer-built cluster on Huawei Cloud
    - **self_built_idc**: IDC on-premises cluster
    
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListAgentDaemonsetInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListAgentDaemonsetInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "access_status": true,
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "show_cluster_log_status": true,
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListAgentDaemonsetInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data_list.[N].latest_version
    boolean    **Definition**
    Whether the version is the latest.
    **Range**
    - **true**: yes.
    - **false**: no.
  data_list.[N].agent_version
    string    **Definition**
    Cluster agent version.
    **Range**
    The value can contain 0 to 32 characters.
  data_list.[N].cluster_name
    string    **Definition**
    Cluster Name
    **Range**
    Length: 0 to 256 characters
  data_list.[N].cluster_id
    string    **Definition**
    Cluster ID.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].namespace
    string    **Definition**
    Namespace.
    **Range**
    The value can contain 1 to 32 characters.
  data_list.[N].cluster_type
    string    **Definition**
    Cluster type.
    **Range**
    The value can contain 1 to 32 characters.
  data_list.[N].node_num
    integer    **Definition**
    Total number of nodes.
    **Range**
    Value range: 0 to 65,535
  data_list.[N].ds_info.desired_num
    integer    **Definition**
    Number of targets.
    **Range**
    Value range: 0 to 65,535
  data_list.[N].ds_info.current_num
    integer    **Definition**
    Quantity.
    **Range**
    Value range: 0 to 65,535
  data_list.[N].ds_info.ready_num
    integer    **Definition**
    Ready quantity
    **Range**
    Value range: 0 to 65,535
  data_list.[N].cluster_status
    string    **Definition**
    Cluster status
    **Constraints**
    N/A
    **Range**
    Its value can be:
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
  data_list.[N].installed_status
    string    **Definition**
    Cluster DS installation status.
    **Constraints**
    N/A
    **Range**
    Its value can be**:
    - **installing**: The component is being installed.
    - **install_success**: The installation is successful.
    - **install_failed**: The installation failed.
    - **partially_success**: The installation is partially successful.
    - **upgrade_success**: The upgrade is successful.
    - **upgrade_failed**: The upgrade failed.
    - **upgrading**: The upgrade is in progress.
    - **none**: not installed
    **Default Value**
    N/A
  data_list.[N].access_status
    string    **Definition**
    Cluster ANP access status.
    **Constraints**
    N/A
    **Range**
    - **not_connect**: not connected
    - **connect_success**: connected
    - **connect_fail**: Connection failed.
    - **connect_disruption**: Connection interrupted.
    
    **Default Value**
    N/A
  data_list.[N].combined_status
    string    **Definition**
    Status of ANP and DS in a cluster.
    **Constraints**
    N/A
    **Range**
    - **accessing**: The access is in progress.
    - **access_error**: Access exception.
    - **running**: The task is being executed.
    - run_error: The cluster is abnormal.
    - **upgrading**: The instance is being upgraded.
    - **upgrade_error**: The upgrade failed.
    
    **Default Value**
    N/A
  data_list.[N].failed_message
    string    **Definition**
    Causes of the cluster plug-in access failure.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].cluster_log_status
    string    **Definition**
    Cluster log access status.
    **Constraints**
    N/A
    **Range**
    - **success**
    - **partial_success**
    
    **Default Value**
    N/A
  data_list.[N].invoked_service
    string    **Definition**
    Invoked service. It is used to identify the CCE free health check report.
    **Constraints**
    N/A
    **Range**
    - **hss**: HSS
    - **cce**: CCE
    
    **Default Value**
    N/A
  data_list.[N].registry_info.registry_type
    string    **Definition**
    Image repository type.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].registry_info.registry_addr
    string    **Definition**
    Image Repository Address
    **Range**
    Length: 1 to 256 characters
  data_list.[N].registry_info.registry_username
    string    **Definition**
    Username of an image repository
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].registry_info.namespace
    string    **Definition**
    Organization
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].resource_info.mode
    string    **Definition**
    Resource limit type: **default**,** customized**, or **adaptive**
    **Range**
    The value ranges from 0 to 32.
  data_list.[N].resource_info.cpu_limit
    string    **Definition**
    Maximum number of CPUs
    **Range**
    The value can contain 0 to 32 characters.
  data_list.[N].resource_info.mem_limit
    string    **Definition**
    Maximum memory size
    **Range**
    The value can contain 0 to 32 characters.
  total_num
    integer    **Definition**
    Total number of connected clusters.
    **Range**
    Value range: 0 to 65,535
  upgradeful_num
    integer    **Definition**
    Total number of clusters to be upgraded.
    **Range**
    Value range: 0 to 65,535
  err_running_num
    integer    **Definition**
    Total number of abnormal clusters.
    **Range**
    Value range: 0 to 65,535
  err_access_num
    integer    **Definition**
    Total number of disconnected clusters.
    **Range**
    Value range: 0 to 65,535
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "access_status": "not_connect",
      "cluster_id": "05677f29-1ab0-4ea0-91a3-a72cb8bae59c",
      "cluster_name": "dfx-master",
      "cluster_status": "Available",
      "cluster_type": "self_built_idc",
      "combined_status": "running",
      "ds_info": {},
      "installed_status": "none",
      "node_num": 0
    },
    {
      "access_status": "connect_success",
      "cluster_id": "3af2ba4f-1c1d-11ef-935c-0255ac100b0f",
      "cluster_name": "cce-hss-jwmtest",
      "cluster_status": "Available",
      "cluster_type": "cce",
      "combined_status": "running",
      "ds_info": {},
      "installed_status": "none",
      "node_num": 2
    }
  ],
  "err_access_num": 1,
  "err_running_num": 0,
  "total_num": 2,
  "upgradeful_num": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
