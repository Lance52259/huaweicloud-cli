# ListClusters

This API is used to query a list of clusters created by a user. This API is incompatible with Sahara.

- Service: MRS (MRS)
- API Version: v1
- Request: `GET /v1.1/{{project_id}}/cluster_infos`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --clusterName
    optional    string    query    Cluster name.
  --clusterState
    optional    string    query    You can query a cluster list by cluster status.
    
    - existing: Query a list of all active clusters except deleted clusters and yearly/monthly clusters that are in the **Order processing** or **Preparing** state.
    
    - history: Query a list of historical clusters, including the clusters that have been deleted, failed to be deleted, failed VM deletion, and failed database update after being deleted.
    
    - starting: Query a list of clusters that are being started.
    
    - running: Query a list of running clusters.
    
    - terminated: Query a list of terminated clusters.
    
    - failed: Query a list of failed clusters.
    
    - abnormal: Query a list of abnormal clusters.
    
    - terminating: Query a list of clusters that are being terminated.
    
    - frozen: Query a list of frozen clusters.
    
    - scaling-out: Query a list of clusters that are being scaled out.
    
    - scaling-in: Query a list of clusters that are being scaled in.
  --currentPage
    optional    string    query    Current page number.
  --enterpriseProjectId
    optional    string    query    Enterprise project ID used to query clusters in a specified enterprise project.
    
    The default value is **0**, indicating the **default** enterprise project.
    
    To obtain the enterprise project ID, see the **id** value in the **enterprise_project field data structure** table in section **Querying the Enterprise Project List** of the **Enterprise Management API Reference**.
  --pageSize
    optional    string    query    Maximum number of clusters displayed on a page. Value range: 1 to 2147483646
  --tags
    optional    string    query    You can query clusters by tag. If you specify multiple tags, the relationship between them is AND.
    
     - The value is in the format of tags=k1*v1,k2*v2,k3*v3.
     - When the values of some tags are empty, the format is tags=k1,k2,k3*v3.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud MRS ListClusters/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MRS ListClusters/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "clusterName": "value",
    "clusterState": "value",
    "currentPage": "value",
    "enterpriseProjectId": "value",
    "pageSize": "value",
    "tags": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud MRS ListClusters/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  clusterTotal
    integer    Total number of clusters in a list.
  clusters.[N].clusterId
    string    Cluster ID.
  clusters.[N].clusterName
    string    Cluster name.
  clusters.[N].totalNodeNum
    string    Total number of nodes deployed in a cluster.
  clusters.[N].clusterState
    string    Cluster status. The options are as follows:
     - starting: The cluster is being started.
     - running: The cluster is running.
     - terminated: The cluster has been terminated.
     - failed: The cluster failed.
     - abnormal: The cluster is abnormal.
     - terminating: The cluster is being terminated.
     - frozen: The cluster has been frozen.
     - scaling-out: The cluster is being scaled out.
     - scaling-in: The cluster is being scaled in.
  clusters.[N].stageDesc
    string    Cluster operation progress description.
     The cluster installation progress includes:
     - Verifying cluster parameters: Cluster parameters are being verified.
     - Applying for cluster resources: Cluster resources are being requested.
     - Creating VM: The VMs are being created.
     - Initializing VM: The VMs are being initialized.
     - Installing MRS Manager: MRS Manager is being installed.
     - Deploying cluster: The cluster is being deployed.
     - Cluster installation failed: Failed to install the cluster.
     The cluster scale-out progress includes:
     - Preparing for cluster expansion: Cluster scale-out is being prepared.
     - Creating VM: The VMs are being created.
     - Initializing VM: The VMs are being initialized.
     - Adding node to the cluster: The nodes are being added to the cluster.
     - Cluster expansion failed: Failed to scale out the cluster.
     The cluster scale-in progress includes:
     - Preparing for cluster shrink: Cluster scale-in is being prepared.
     - Decommissioning instance: The instance is being decommissioned.
     - Deleting VM: The VMs are being deleted.
     - Deleting node from the cluster: The nodes are being deleted from the cluster.
     - Cluster shrink failed: Failed to scale in the cluster.
     If the cluster installation, scale-out, or scale-in fails, **stageDesc** will display the failure cause.
  clusters.[N].createAt
    string    Cluster creation time, which is a 10-bit timestamp.
  clusters.[N].updateAt
    string    Cluster update time, which is a 10-bit timestamp.
  clusters.[N].chargingStartTime
    string    Start time of billing.
  clusters.[N].billingType
    string    Cluster billing mode.
  clusters.[N].dataCenter
    string    Cluster work region.
  clusters.[N].vpc
    string    VPC name.
  clusters.[N].vpcId
    string    VPC ID.
  clusters.[N].duration
    string    Cluster subscription duration.
  clusters.[N].fee
    string    Cluster creation fee, which is automatically calculated.
  clusters.[N].hadoopVersion
    string    Hadoop version.
  clusters.[N].componentList.[N].componentId
    string    Component ID.
  clusters.[N].componentList.[N].componentName
    string    Component name.
  clusters.[N].componentList.[N].componentVersion
    string    Component version.
  clusters.[N].componentList.[N].componentDesc
    string    Component description.
  clusters.[N].externalIp
    string    External IP address.
  clusters.[N].externalAlternateIp
    string    Backup external IP address.
  clusters.[N].internalIp
    string    Internal IP address.
  clusters.[N].deploymentId
    string    Cluster deployment ID.
  clusters.[N].remark
    string    Cluster remarks.
  clusters.[N].orderId
    string    Cluster creation order ID.
  clusters.[N].azId
    string    AZ ID.
  clusters.[N].azName
    string    AZ name.
  clusters.[N].azCode
    string    AZ name (en).
  clusters.[N].availabilityZoneId
    string    Availability Zone ID
  clusters.[N].instanceId
    string    Instance ID.
  clusters.[N].vnc
    string    URI for remotely logging in to an ECS.
  clusters.[N].tenantId
    string    Project ID.
  clusters.[N].volumeSize
    integer    Disk storage space.
  clusters.[N].volumeType
    string    Disk type.
  clusters.[N].subnetId
    string    Subnet ID.
  clusters.[N].subnetName
    string    Subnet name.
  clusters.[N].securityGroupsId
    string    Security group ID.
  clusters.[N].slaveSecurityGroupsId
    string    Security group ID of a non-master node. Currently, one MRS cluster uses only one security group. Therefore, this field has been deprecated. For compatibility purposes, the value of this field is the same as that of **securityGroupsId**.
  clusters.[N].bootstrapScripts.[N].name
    string    Name of a bootstrap action script. It must be unique in a cluster.
    
     The value can contain only digits, letters, spaces, hyphens (-), and underscores (_) and must not start with a space.
    
     The value can contain 1 to 64 characters.
  clusters.[N].bootstrapScripts.[N].uri
    string    Path of a bootstrap action script. Set this parameter to an OBS bucket path or a local VM path.
     - OBS bucket path: Enter a script path manually. For example, enter the path of the public sample script provided by MRS. Example: s3a://bootstrap/presto/presto-install.sh. If **dualroles** is installed, the parameter of the **presto-install.sh** script is **dualroles**. If **worker** is installed, the parameter of the **presto-install.sh** script is **worker**. Based on the Presto usage habit, you are advised to install **dualroles** on the active master nodes and **worker** on the core nodes.
     - Local VM path: Enter a script path. The script path must start with a slash (/) and end with **.sh**.
  clusters.[N].bootstrapScripts.[N].parameters
    string    Bootstrap action script parameters.
  clusters.[N].bootstrapScripts.[N].nodes.[N]
    array<string>    Name of the node group where the customized automation script is executed (Non-custom clusters can also use node types, including Master, Core, and Task.)
  clusters.[N].bootstrapScripts.[N].active_master
    boolean    Whether the bootstrap action script runs only on active master nodes.
     The default value is **false**, indicating that the bootstrap action script can run on all master nodes.
  clusters.[N].bootstrapScripts.[N].fail_action
    string    Whether to continue executing subsequent scripts and creating a cluster after the bootstrap action script fails to be executed.
    
     The default value is **errorout**, indicating that the action is stopped.
    
     Enums:
     - continue: Continue to execute subsequent scripts.
     - errorout: Stop the action.
  clusters.[N].bootstrapScripts.[N].before_component_start
    boolean    Time when the bootstrap action script is executed. Currently, the following two options are available: **Before component start** and **After component start**
     The default value is **false**, indicating that the bootstrap action script is executed after the component is started.
  clusters.[N].bootstrapScripts.[N].start_time
    integer    Execution time of a single boot action script.
  clusters.[N].bootstrapScripts.[N].state
    string    Running status of a single boot action script.
    - PENDING
    - IN_PROGRESS
    - SUCCESS
    - FAILURE
  clusters.[N].bootstrapScripts.[N].action_stages.[N]
    array<string>    Enums:
     - BEFORE_COMPONENT_FIRST_START: before the component starts for the first time
     - AFTER_COMPONENT_FIRST_START: after the component starts for the first time
     - BEFORE_SCALE_IN: before scale-in
     - AFTER_SCALE_IN: after scale-in
     - BEFORE_SCALE_OUT: before scale-out
     - AFTER_SCALE_OUT: after scale-out
  clusters.[N].safeMode
    integer    Running mode of an MRS cluster.
     - 0: Normal cluster
     - 1: Security cluster
  clusters.[N].clusterVersion
    string    Cluster version.
  clusters.[N].nodePublicCertName
    string    Name of the public key file.
  clusters.[N].masterNodeIp
    string    IP address of a master node.
  clusters.[N].privateIpFirst
    string    Preferred private IP address.
  clusters.[N].errorInfo
    string    Error information.
  clusters.[N].tags
    string    Tag information.
  clusters.[N].masterNodeNum
    string    Number of master nodes deployed in a cluster.
  clusters.[N].coreNodeNum
    string    Number of core nodes deployed in a cluster.
  clusters.[N].masterNodeSize
    string    Instance specifications of a master node.
  clusters.[N].coreNodeSize
    string    Instance specifications of a core node.
  clusters.[N].masterNodeProductId
    string    Product ID of a master node.
  clusters.[N].masterNodeSpecId
    string    Specifications ID of a master node.
  clusters.[N].coreNodeProductId
    string    Product ID of a core node.
  clusters.[N].coreNodeSpecId
    string    Specifications ID of a core node.
  clusters.[N].masterDataVolumeType
    string    Data disk storage type of the master node. Currently, SATA, SAS, and SSD are supported.
  clusters.[N].masterDataVolumeSize
    integer    Data disk storage space of the master node. To increase data storage capacity, you can add disks when creating a cluster.
     Value range: 100 GB to 32,000 GB. When assigning a value to this parameter, you only need to pass a number, without the unit.
  clusters.[N].masterDataVolumeCount
    integer    Number of data disks of the master node.
     The value can be set to **1** only.
  clusters.[N].coreDataVolumeType
    string    Data disk storage type of the core node. Currently, SATA, SAS, and SSD are supported.
  clusters.[N].coreDataVolumeSize
    integer    Data disk storage space of the core node. To increase data storage capacity, you can add disks when creating a cluster.
     Value range: 100 GB to 32,000 GB. When assigning a value to this parameter, you only need to pass a number, without the unit.
  clusters.[N].coreDataVolumeCount
    integer    Number of data disks of the core node.
     Value range: 1 to 10
  clusters.[N].enterpriseProjectId
    string    Enterprise project ID.
  clusters.[N].isMrsManagerFinish
    boolean    Whether MRS Manager installation is complete during cluster creation.
     - true: MRS Manager installation is complete.
     - false: MRS Manager installation is not complete.
  clusters.[N].clusterType
    integer    Cluster type.
  clusters.[N].logCollection
    integer    Whether to collect logs when cluster installation fails.
     - 0: Do not collect.
     - 1: Collect.
  clusters.[N].periodType
    integer    Whether the subscription type is yearly or monthly.
     - 0: monthly subscription
     - 1: yearly subscription
  clusters.[N].scale
    string    Node change status. If this parameter is left blank, the cluster nodes are not changed.
     The value can be:
     - scaling-out: The cluster is being scaled out.
     - scaling-in: The cluster is being scaled in.
     - scaling-error: The cluster is in the running state and fails in the last scale-out, scale-in, or specifications upgrade.
     - scaling-up: The master node specifications are being scaled up.
     - scaling_up_first: The standby master node specifications are being scaled up.
     - scaled_up_first: The standby master node specifications have been scaled up successfully.
     - scaled-up-success: The master node specifications have been scaled up successfully.
  clusters.[N].nodeGroups.[N].GroupName
    string    Node group name.
  clusters.[N].nodeGroups.[N].NodeNum
    integer    Number of nodes. The value ranges from 0 to 500. The minimum number of master and core nodes is 1 and the total number of core and task nodes cannot exceed 500.
  clusters.[N].nodeGroups.[N].NodeSize
    string    Instance specifications of a node.
  clusters.[N].nodeGroups.[N].NodeSpecId
    string    Instance specifications ID of a node.
  clusters.[N].nodeGroups.[N].VmProductId
    string    VM product ID of a node.
  clusters.[N].nodeGroups.[N].VmSpecCode
    string    VM specifications of a node.
  clusters.[N].nodeGroups.[N].NodeProductId
    string    Instance product ID of a node.
  clusters.[N].nodeGroups.[N].RootVolumeSize
    integer    System disk size of a node. This parameter is not configurable and its default value is **40 GB**.
  clusters.[N].nodeGroups.[N].RootVolumeProductId
    string    System disk product ID of a node.
  clusters.[N].nodeGroups.[N].RootVolumeType
    string    System disk type of a node.
  clusters.[N].nodeGroups.[N].RootVolumeResourceSpecCode
    string    System disk product specifications of a node.
  clusters.[N].nodeGroups.[N].RootVolumeResourceType
    string    System disk product type of a node.。
  clusters.[N].nodeGroups.[N].DataVolumeType
    string    Data disk storage type of a node. Currently, SATA, SAS, and SSD are supported.
    
     - SATA: Common I/O
     - SAS: High I/O
     - SSD: Ultra-high I/O
  clusters.[N].nodeGroups.[N].DataVolumeCount
    integer    Number of data disks of a node.
  clusters.[N].nodeGroups.[N].DataVolumeSize
    integer    Data disk storage space of a node.
  clusters.[N].nodeGroups.[N].DataVolumeProductId
    string    Data disk product ID of a node.
  clusters.[N].nodeGroups.[N].DataVolumeResourceSpecCode
    string    Data disk product specifications of a node.
  clusters.[N].nodeGroups.[N].DataVolumeResourceType
    string    Data disk product type of a node.
  clusters.[N].taskNodeGroups.[N].GroupName
    string    Node group name.
  clusters.[N].taskNodeGroups.[N].NodeNum
    integer    Number of nodes. The value ranges from 0 to 500. The minimum number of master and core nodes is 1 and the total number of core and task nodes cannot exceed 500.
  clusters.[N].taskNodeGroups.[N].NodeSize
    string    Instance specifications of a node.
  clusters.[N].taskNodeGroups.[N].NodeSpecId
    string    Instance specifications ID of a node.
  clusters.[N].taskNodeGroups.[N].VmProductId
    string    VM product ID of a node.
  clusters.[N].taskNodeGroups.[N].VmSpecCode
    string    VM specifications of a node.
  clusters.[N].taskNodeGroups.[N].NodeProductId
    string    Instance product ID of a node.
  clusters.[N].taskNodeGroups.[N].RootVolumeSize
    integer    System disk size of a node. This parameter is not configurable and its default value is **40 GB**.
  clusters.[N].taskNodeGroups.[N].RootVolumeProductId
    string    System disk product ID of a node.
  clusters.[N].taskNodeGroups.[N].RootVolumeType
    string    System disk type of a node.
  clusters.[N].taskNodeGroups.[N].RootVolumeResourceSpecCode
    string    System disk product specifications of a node.
  clusters.[N].taskNodeGroups.[N].RootVolumeResourceType
    string    System disk product type of a node.。
  clusters.[N].taskNodeGroups.[N].DataVolumeType
    string    Data disk storage type of a node. Currently, SATA, SAS, and SSD are supported.
    
     - SATA: Common I/O
     - SAS: High I/O
     - SSD: Ultra-high I/O
  clusters.[N].taskNodeGroups.[N].DataVolumeCount
    integer    Number of data disks of a node.
  clusters.[N].taskNodeGroups.[N].DataVolumeSize
    integer    Data disk storage space of a node.
  clusters.[N].taskNodeGroups.[N].DataVolumeProductId
    string    Data disk product ID of a node.
  clusters.[N].taskNodeGroups.[N].DataVolumeResourceSpecCode
    string    Data disk product specifications of a node.
  clusters.[N].taskNodeGroups.[N].DataVolumeResourceType
    string    Data disk product type of a node.
  clusters.[N].eipId
    string    Unique ID of the cluster EIP
  clusters.[N].eipAddress
    string    IPv4 address of the cluster EIP
  clusters.[N].eipv6Address
    string    IPv6 address of the cluster EIP. This parameter is not returned when an IPv4 address is used.
  clusters.[N].azCategory
    integer    Represents the type of the current availability zone.
    - 0: Main availability zone of the public cloud
    - 21: Home availability zone
    - 41: Edge availability zone
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "clusterTotal": "1",
  "clusters": [
    {
      "azCode": null,
      "azId": null,
      "azName": "az1.dc1",
      "billingType": "Metered",
      "bootstrapScripts": [
        {
          "action_stages": [
            "AFTER_SCALE_IN",
            "AFTER_SCALE_OUT"
          ],
          "active_master": true,
          "before_component_start": true,
          "fail_action": "errorout",
          "name": "test1-success",
          "nodes": [
            "master",
            "core"
          ],
          "parameters": "",
          "start_time": 1527681083,
          "state": "SUCCESS",
          "uri": "s3a://bootscript/script/simple/basic_success.sh"
        }
      ],
      "chargingStartTime": "1498273733",
      "clusterId": "bc134369-294c-42b7-a707-b2036ba38524",
      "clusterName": "mrs_D0zW",
      "clusterState": "terminated",
      "clusterType": "0",
      "clusterVersion": null,
      "componentList": [
        {
          "componentDesc": "A framework that allows for the distributed processing of large data sets across clusters.",
          "componentId": "MRS 3.1.0_001",
          "componentName": "Hadoop",
          "componentVersion": "3.1.1"
        },
        {
          "componentDesc": "A scalable, distributed database that supports structured data storage for large tables.",
          "componentId": "MRS 3.1.0_003",
          "componentName": "HBase",
          "componentVersion": "2.1.1"
        },
        {
          "componentDesc": "A fast and general engine for large-scale data processing.",
          "componentId": "MRS 3.1.0_002",
          "componentName": "Spark",
          "componentVersion": "2.3.2"
        },
        {
          "componentDesc": "A data warehouse infrastructure that provides data summarization and ad hoc querying.",
          "componentId": "MRS 3.1.0_004",
          "componentName": "Hive",
          "componentVersion": "3.1.0"
        }
      ],
      "coreDataVolumeCount": "1",
      "coreDataVolumeSize": "100",
      "coreDataVolumeType": "SATA",
      "coreNodeNum": "3",
      "coreNodeProductId": null,
      "coreNodeSize": null,
      "coreNodeSpecId": null,
      "createAt": "1498272043",
      "dataCenter": "cn-north-1",
      "deploymentId": null,
      "duration": "0",
      "errorInfo": "",
      "externalAlternateIp": null,
      "externalIp": null,
      "fee": null,
      "hadoopVersion": null,
      "instanceId": null,
      "internalIp": null,
      "isMrsManagerFinish": false,
      "logCollection": "1",
      "masterDataVolumeCount": "1",
      "masterDataVolumeSize": "200",
      "masterDataVolumeType": "SATA",
      "masterNodeIp": "unknown",
      "masterNodeNum": "2",
      "masterNodeProductId": null,
      "masterNodeSize": null,
      "masterNodeSpecId": null,
      "nodeGroups": [
        {
          "DataVolumeCount": "1",
          "DataVolumeProductId": "16c1dcf0897249758b1ec276d06e0572",
          "DataVolumeResourceSpecCode": "",
          "DataVolumeResourceType": "",
          "DataVolumeSize": "100",
          "DataVolumeType": "SATA",
          "GroupName": "master_node_default_group",
          "NodeNum": "1",
          "NodeProductId": "dc970349d128460e960a0c2b826c427c",
          "NodeSize": "s3.xlarge.2.linux.bigdata",
          "NodeSpecId": "cdc6035a249a40249312f5ef72a23cd7",
          "RootVolumeProductId": "16c1dcf0897249758b1ec276d06e0572",
          "RootVolumeResourceSpecCode": "",
          "RootVolumeResourceType": "",
          "RootVolumeSize": "40",
          "RootVolumeType": "SATA",
          "VmProductId": "",
          "VmSpecCode": null
        },
        {
          "DataVolumeCount": "1",
          "DataVolumeProductId": "16c1dcf0897249758b1ec276d06e0572",
          "DataVolumeResourceSpecCode": "",
          "DataVolumeResourceType": "",
          "DataVolumeSize": "100",
          "DataVolumeType": "SATA",
          "GroupName": "core_node_analysis_group",
          "NodeNum": "1",
          "NodeProductId": "dc970349d128460e960a0c2b826c427c",
          "NodeSize": "s3.xlarge.2.linux.bigdata",
          "NodeSpecId": "cdc6035a249a40249312f5ef72a23cd7",
          "RootVolumeProductId": "16c1dcf0897249758b1ec276d06e0572",
          "RootVolumeResourceSpecCode": "",
          "RootVolumeResourceType": "",
          "RootVolumeSize": "40",
          "RootVolumeType": "SATA",
          "VmProductId": "",
          "VmSpecCode": null
        },
        {
          "DataVolumeCount": "1",
          "DataVolumeProductId": "16c1dcf0897249758b1ec276d06e0572",
          "DataVolumeResourceSpecCode": "",
          "DataVolumeResourceType": "",
          "DataVolumeSize": "100",
          "DataVolumeType": "SATA",
          "GroupName": "task_node_analysis_group",
          "NodeNum": "1",
          "NodeProductId": "dc970349d128460e960a0c2b826c427c",
          "NodeSize": "s3.xlarge.2.linux.bigdata",
          "NodeSpecId": "cdc6035a249a40249312f5ef72a23cd7",
          "RootVolumeProductId": "16c1dcf0897249758b1ec276d06e0572",
          "RootVolumeResourceSpecCode": "",
          "RootVolumeResourceType": "",
          "RootVolumeSize": "40",
          "RootVolumeType": "SATA",
          "VmProductId": "",
          "VmSpecCode": null
        }
      ],
      "nodePublicCertName": null,
      "orderId": null,
      "periodType": "0",
      "privateIpFirst": null,
      "remark": "",
      "safeMode": "0",
      "securityGroupsId": null,
      "slaveSecurityGroupsId": null,
      "stageDesc": "Installing MRS Manager",
      "subnetId": null,
      "subnetName": null,
      "taskNodeGroups": [
        {
          "DataVolumeCount": "1",
          "DataVolumeProductId": "16c1dcf0897249758b1ec276d06e0572",
          "DataVolumeResourceSpecCode": "",
          "DataVolumeResourceType": "",
          "DataVolumeSize": "100",
          "DataVolumeType": "SATA",
          "GroupName": "task_node_default_group",
          "NodeNum": "1",
          "NodeProductId": "dc970349d128460e960a0c2b826c427c",
          "NodeSize": "s3.xlarge.2.linux.bigdata",
          "NodeSpecId": "cdc6035a249a40249312f5ef72a23cd7",
          "RootVolumeProductId": "16c1dcf0897249758b1ec276d06e0572",
          "RootVolumeResourceSpecCode": "",
          "RootVolumeResourceType": "",
          "RootVolumeSize": "40",
          "RootVolumeType": "SATA",
          "VmProductId": "",
          "VmSpecCode": null
        }
      ],
      "tenantId": null,
      "updateAt": "1498636753",
      "vnc": "v2/5a3314075bfa49b9ae360f4ecd333695/servers/e2cda891-232e-4703-995e-3b1406add01d/action",
      "volumeSize": "0",
      "volumeType": null,
      "vpc": null
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
