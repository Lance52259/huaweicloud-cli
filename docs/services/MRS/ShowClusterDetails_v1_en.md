# ShowClusterDetails

This API is used to query details about a specified cluster. This API is incompatible with Sahara.

- Service: MRS (MRS)
- API Version: v1
- Request: `GET /v1.1/{{project_id}}/cluster_infos/{{cluster_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details about how to obtain a cluster ID, see [Obtaining a Cluster ID](https://support.huaweicloud.com/en-us/api-mrs/mrs_02_0091.html).
```

## Examples

```bash
hcloud MRS ShowClusterDetails/v1 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  cluster.clusterId
    string    Cluster ID.
  cluster.clusterName
    string    Cluster name.
  cluster.totalNodeNum
    string    Total number of nodes deployed in a cluster.
  cluster.clusterState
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
  cluster.stageDesc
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
  cluster.createAt
    string    Cluster creation time, which is a 10-bit timestamp.
  cluster.updateAt
    string    Cluster update time, which is a 10-bit timestamp.
  cluster.chargingStartTime
    string    Start time of billing.
  cluster.billingType
    string    Cluster billing mode.
  cluster.dataCenter
    string    Cluster work region.
  cluster.vpc
    string    VPC name.
  cluster.vpcId
    string    VPC ID.
  cluster.duration
    string    Cluster subscription duration.
  cluster.fee
    string    Cluster creation fee, which is automatically calculated.
  cluster.hadoopVersion
    string    Hadoop version.
  cluster.componentList.[N].componentId
    string    Component ID.
  cluster.componentList.[N].componentName
    string    Component name.
  cluster.componentList.[N].componentVersion
    string    Component version.
  cluster.componentList.[N].componentDesc
    string    Component description.
  cluster.externalIp
    string    External IP address.
  cluster.externalAlternateIp
    string    Backup external IP address.
  cluster.internalIp
    string    Internal IP address.
  cluster.deploymentId
    string    Cluster deployment ID.
  cluster.remark
    string    Cluster remarks.
  cluster.orderId
    string    Cluster creation order ID.
  cluster.azId
    string    AZ ID.
  cluster.azName
    string    AZ name.
  cluster.azCode
    string    AZ name (en).
  cluster.availabilityZoneId
    string    Availability Zone ID
  cluster.instanceId
    string    Instance ID.
  cluster.vnc
    string    URI for remotely logging in to an ECS.
  cluster.tenantId
    string    Project ID.
  cluster.volumeSize
    integer    Disk storage space.
  cluster.volumeType
    string    Disk type.
  cluster.subnetId
    string    Subnet ID.
  cluster.subnetName
    string    Subnet name.
  cluster.securityGroupsId
    string    Security group ID.
  cluster.slaveSecurityGroupsId
    string    Security group ID of a non-master node. Currently, one MRS cluster uses only one security group. Therefore, this field has been deprecated. For compatibility purposes, the value of this field is the same as that of **securityGroupsId**.
  cluster.bootstrapScripts.[N].name
    string    Name of a bootstrap action script. It must be unique in a cluster.
    
     The value can contain only digits, letters, spaces, hyphens (-), and underscores (_) and must not start with a space.
    
     The value can contain 1 to 64 characters.
  cluster.bootstrapScripts.[N].uri
    string    Path of a bootstrap action script. Set this parameter to an OBS bucket path or a local VM path.
     - OBS bucket path: Enter a script path manually. For example, enter the path of the public sample script provided by MRS. Example: s3a://bootstrap/presto/presto-install.sh. If **dualroles** is installed, the parameter of the **presto-install.sh** script is **dualroles**. If **worker** is installed, the parameter of the **presto-install.sh** script is **worker**. Based on the Presto usage habit, you are advised to install **dualroles** on the active master nodes and **worker** on the core nodes.
     - Local VM path: Enter a script path. The script path must start with a slash (/) and end with **.sh**.
  cluster.bootstrapScripts.[N].parameters
    string    Bootstrap action script parameters.
  cluster.bootstrapScripts.[N].nodes.[N]
    array<string>    Name of the node group where the customized automation script is executed (Non-custom clusters can also use node types, including Master, Core, and Task.)
  cluster.bootstrapScripts.[N].active_master
    boolean    Whether the bootstrap action script runs only on active master nodes.
     The default value is **false**, indicating that the bootstrap action script can run on all master nodes.
  cluster.bootstrapScripts.[N].fail_action
    string    Whether to continue executing subsequent scripts and creating a cluster after the bootstrap action script fails to be executed.
    
     The default value is **errorout**, indicating that the action is stopped.
    
     Enums:
     - continue: Continue to execute subsequent scripts.
     - errorout: Stop the action.
  cluster.bootstrapScripts.[N].before_component_start
    boolean    Time when the bootstrap action script is executed. Currently, the following two options are available: **Before component start** and **After component start**
     The default value is **false**, indicating that the bootstrap action script is executed after the component is started.
  cluster.bootstrapScripts.[N].start_time
    integer    Execution time of a single boot action script.
  cluster.bootstrapScripts.[N].state
    string    Running status of a single boot action script.
    - PENDING
    - IN_PROGRESS
    - SUCCESS
    - FAILURE
  cluster.bootstrapScripts.[N].action_stages.[N]
    array<string>    Enums:
     - BEFORE_COMPONENT_FIRST_START: before the component starts for the first time
     - AFTER_COMPONENT_FIRST_START: after the component starts for the first time
     - BEFORE_SCALE_IN: before scale-in
     - AFTER_SCALE_IN: after scale-in
     - BEFORE_SCALE_OUT: before scale-out
     - AFTER_SCALE_OUT: after scale-out
  cluster.safeMode
    integer    Running mode of an MRS cluster.
     - 0: Normal cluster
     - 1: Security cluster
  cluster.clusterVersion
    string    Cluster version.
  cluster.nodePublicCertName
    string    Name of the public key file.
  cluster.masterNodeIp
    string    IP address of a master node.
  cluster.privateIpFirst
    string    Preferred private IP address.
  cluster.errorInfo
    string    Error information.
  cluster.tags
    string    Tag information.
  cluster.masterNodeNum
    string    Number of master nodes deployed in a cluster.
  cluster.coreNodeNum
    string    Number of core nodes deployed in a cluster.
  cluster.masterNodeSize
    string    Instance specifications of a master node.
  cluster.coreNodeSize
    string    Instance specifications of a core node.
  cluster.masterNodeProductId
    string    Product ID of a master node.
  cluster.masterNodeSpecId
    string    Specifications ID of a master node.
  cluster.coreNodeProductId
    string    Product ID of a core node.
  cluster.coreNodeSpecId
    string    Specifications ID of a core node.
  cluster.masterDataVolumeType
    string    Data disk storage type of the master node. Currently, SATA, SAS, and SSD are supported.
  cluster.masterDataVolumeSize
    integer    Data disk storage space of the master node. To increase data storage capacity, you can add disks when creating a cluster.
     Value range: 100 GB to 32,000 GB. When assigning a value to this parameter, you only need to pass a number, without the unit.
  cluster.masterDataVolumeCount
    integer    Number of data disks of the master node.
     The value can be set to **1** only.
  cluster.coreDataVolumeType
    string    Data disk storage type of the core node. Currently, SATA, SAS, and SSD are supported.
  cluster.coreDataVolumeSize
    integer    Data disk storage space of the core node. To increase data storage capacity, you can add disks when creating a cluster.
     Value range: 100 GB to 32,000 GB. When assigning a value to this parameter, you only need to pass a number, without the unit.
  cluster.coreDataVolumeCount
    integer    Number of data disks of the core node.
     Value range: 1 to 10
  cluster.enterpriseProjectId
    string    Enterprise project ID.
  cluster.isMrsManagerFinish
    boolean    Whether MRS Manager installation is complete during cluster creation.
     - true: MRS Manager installation is complete.
     - false: MRS Manager installation is not complete.
  cluster.clusterType
    integer    Cluster type.
  cluster.logCollection
    integer    Whether to collect logs when cluster installation fails.
     - 0: Do not collect.
     - 1: Collect.
  cluster.periodType
    integer    Whether the subscription type is yearly or monthly.
     - 0: monthly subscription
     - 1: yearly subscription
  cluster.scale
    string    Node change status. If this parameter is left blank, the cluster nodes are not changed.
     The value can be:
     - scaling-out: The cluster is being scaled out.
     - scaling-in: The cluster is being scaled in.
     - scaling-error: The cluster is in the running state and fails in the last scale-out, scale-in, or specifications upgrade.
     - scaling-up: The master node specifications are being scaled up.
     - scaling_up_first: The standby master node specifications are being scaled up.
     - scaled_up_first: The standby master node specifications have been scaled up successfully.
     - scaled-up-success: The master node specifications have been scaled up successfully.
  cluster.nodeGroups.[N].GroupName
    string    Node group name.
  cluster.nodeGroups.[N].NodeNum
    integer    Number of nodes. The value ranges from 0 to 500. The minimum number of master and core nodes is 1 and the total number of core and task nodes cannot exceed 500.
  cluster.nodeGroups.[N].NodeSize
    string    Instance specifications of a node.
  cluster.nodeGroups.[N].NodeSpecId
    string    Instance specifications ID of a node.
  cluster.nodeGroups.[N].VmProductId
    string    VM product ID of a node.
  cluster.nodeGroups.[N].VmSpecCode
    string    VM specifications of a node.
  cluster.nodeGroups.[N].NodeProductId
    string    Instance product ID of a node.
  cluster.nodeGroups.[N].RootVolumeSize
    integer    System disk size of a node. This parameter is not configurable and its default value is **40 GB**.
  cluster.nodeGroups.[N].RootVolumeProductId
    string    System disk product ID of a node.
  cluster.nodeGroups.[N].RootVolumeType
    string    System disk type of a node.
  cluster.nodeGroups.[N].RootVolumeResourceSpecCode
    string    System disk product specifications of a node.
  cluster.nodeGroups.[N].RootVolumeResourceType
    string    System disk product type of a node.。
  cluster.nodeGroups.[N].DataVolumeType
    string    Data disk storage type of a node. Currently, SATA, SAS, and SSD are supported.
    
     - SATA: Common I/O
     - SAS: High I/O
     - SSD: Ultra-high I/O
  cluster.nodeGroups.[N].DataVolumeCount
    integer    Number of data disks of a node.
  cluster.nodeGroups.[N].DataVolumeSize
    integer    Data disk storage space of a node.
  cluster.nodeGroups.[N].DataVolumeProductId
    string    Data disk product ID of a node.
  cluster.nodeGroups.[N].DataVolumeResourceSpecCode
    string    Data disk product specifications of a node.
  cluster.nodeGroups.[N].DataVolumeResourceType
    string    Data disk product type of a node.
  cluster.taskNodeGroups.[N].GroupName
    string    Node group name.
  cluster.taskNodeGroups.[N].NodeNum
    integer    Number of nodes. The value ranges from 0 to 500. The minimum number of master and core nodes is 1 and the total number of core and task nodes cannot exceed 500.
  cluster.taskNodeGroups.[N].NodeSize
    string    Instance specifications of a node.
  cluster.taskNodeGroups.[N].NodeSpecId
    string    Instance specifications ID of a node.
  cluster.taskNodeGroups.[N].VmProductId
    string    VM product ID of a node.
  cluster.taskNodeGroups.[N].VmSpecCode
    string    VM specifications of a node.
  cluster.taskNodeGroups.[N].NodeProductId
    string    Instance product ID of a node.
  cluster.taskNodeGroups.[N].RootVolumeSize
    integer    System disk size of a node. This parameter is not configurable and its default value is **40 GB**.
  cluster.taskNodeGroups.[N].RootVolumeProductId
    string    System disk product ID of a node.
  cluster.taskNodeGroups.[N].RootVolumeType
    string    System disk type of a node.
  cluster.taskNodeGroups.[N].RootVolumeResourceSpecCode
    string    System disk product specifications of a node.
  cluster.taskNodeGroups.[N].RootVolumeResourceType
    string    System disk product type of a node.。
  cluster.taskNodeGroups.[N].DataVolumeType
    string    Data disk storage type of a node. Currently, SATA, SAS, and SSD are supported.
    
     - SATA: Common I/O
     - SAS: High I/O
     - SSD: Ultra-high I/O
  cluster.taskNodeGroups.[N].DataVolumeCount
    integer    Number of data disks of a node.
  cluster.taskNodeGroups.[N].DataVolumeSize
    integer    Data disk storage space of a node.
  cluster.taskNodeGroups.[N].DataVolumeProductId
    string    Data disk product ID of a node.
  cluster.taskNodeGroups.[N].DataVolumeResourceSpecCode
    string    Data disk product specifications of a node.
  cluster.taskNodeGroups.[N].DataVolumeResourceType
    string    Data disk product type of a node.
  cluster.eipId
    string    Unique ID of the cluster EIP
  cluster.eipAddress
    string    IPv4 address of the cluster EIP
  cluster.eipv6Address
    string    IPv6 address of the cluster EIP. This parameter is not returned when an IPv4 address is used.
  cluster.azCategory
    integer    Represents the type of the current availability zone.
    - 0: Main availability zone of the public cloud
    - 21: Home availability zone
    - 41: Edge availability zone
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cluster": {
    "azId": "null",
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
        "start_time": "1527681083",
        "state": "SUCCESS",
        "uri": "s3a://bootscript/script/simple/basic_success.sh"
      }
    ],
    "clusterId": "bdb064ff-2855-4624-90d5-e9a6376abd6e",
    "clusterName": "c17022001",
    "clusterState": "scaling-in",
    "clusterType": "",
    "clusterVersion": "MRS 2.1.0",
    "componentList": [
      {
        "componentDesc": "A framework that allows for the distributed processing of large data sets across clusters.",
        "componentId": "MRS 3.1.0_001",
        "componentName": "Hadoop",
        "componentVersion": "3.1.1"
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
      },
      {
        "componentDesc": "A scalable, distributed database that supports structured data storage for large tables.",
        "componentId": "MRS 3.1.0_003",
        "componentName": "HBase",
        "componentVersion": "2.1.1"
      }
    ],
    "coreDataVolumeCount": "1",
    "coreDataVolumeSize": "100",
    "coreDataVolumeType": "SATA",
    "coreNodeNum": "3",
    "coreNodeProductId": "dc970349d128460e960a0c2b826c427c",
    "coreNodeSize": "s1.xlarge.linux.bigdata",
    "coreNodeSpecId": "cdc6035a249a40249312f5ef72a23cd7",
    "createAt": "1487570757",
    "dataCenter": "cn-north-1",
    "deploymentId": "4ac46ca7-a488-4b91-82c2-e4d7aa9c40c2",
    "duration": "0",
    "eipAddress": "100.XXX.XXX.XXX",
    "eipId": "b16dd5eb-5e5b-486a-906a-2e8f6e814a7a",
    "eipv6Address": "2403:XXXX:XXXX::XXXX:XXXX",
    "errorInfo": null,
    "externalAlternateIp": "100.XXX.XXX.XXX",
    "externalIp": "100.XXX.XXX.XXX",
    "fee": "0",
    "hadoopVersion": "",
    "instanceId": "4ac46ca7-a488-4b91-82c2-e4d7aa9c40c2",
    "internalIp": "192.XXX.XXX.XXX",
    "isMrsManagerFinish": false,
    "logCollection": "1",
    "masterDataVolumeCount": "1",
    "masterDataVolumeSize": "200",
    "masterDataVolumeType": "SATA",
    "masterNodeIp": "192.XXX.XXX.XXX",
    "masterNodeNum": "2",
    "masterNodeProductId": "b35cf2d2348a445ca74b32289a160882",
    "masterNodeSize": "s3.2xlarge.2.linux.bigdata",
    "masterNodeSpecId": "8ab05e503b4c42abb304e2489560063b",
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
    "nodePublicCertName": "myp",
    "orderId": "null",
    "periodType": "0",
    "privateIpFirst": "192.XXX.XXX.XXX",
    "remark": "",
    "safeMode": "1",
    "securityGroupsId": "930e34e2-195d-401f-af07-0b64ea6603f8",
    "slaveSecurityGroupsId": "2ef3343e-3477-4a0d-80fe-4d874e4f81b8",
    "stageDesc": "Installing MRS Manager",
    "subnetId": "6b96eec3-4f8d-4c83-93e2-6ec625001d7c",
    "subnetName": "subnet-ftest",
    "tags": "k1=v1,k2=v2,k3=v3",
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
    "tenantId": "3f99e3319a8943ceb15c584f3325d064",
    "updateAt": "1487668974",
    "vnc": null,
    "volumeSize": "100",
    "volumeType": "SATA",
    "vpc": "vpc-autotest",
    "vpcId": "e2978efd-ca12-4058-9332-1ca0bfbab592"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
