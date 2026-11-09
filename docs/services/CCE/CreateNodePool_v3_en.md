# CreateNodePool

This API is used to create a node pool in a specified cluster. This API can be called only when the cluster is in the available, scaling-out, or scaling-in state.

When creating a node pool in a cluster of v1.21, you can bind security groups to the node pool. A maximum of five security groups can be bound to a node pool.

After the security groups of a node pool are updated, the update takes effect only for newly created pods. You are advised to evict the original pods on the node.

> If there is no cluster, [create one](cce_02_0236.xml).
> The URL for cluster management is in the format of **https://Endpoint/uri**. In the URL, **uri** indicates the resource path, that is, the path for API access.

- Service: CCE (CCE)
- API Version: v3
- Request: `POST /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/nodepools`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml).
  --apiVersion
    required    string    body    API version. The value is fixed at **v3**.
  --kind
    required    string    body    API type. The value is fixed at **NodePool**.
  --metadata.name
    required    string    body    Node pool name.
    
    > Naming rules:
    >
    > Enter 1 to 50 characters, starting with a lowercase letter and not ending with a hyphen (-). Only lowercase letters, digits, and hyphens (-) are allowed.
    >
    >  - You cannot create node pools named DefaultPool.
  --metadata.annotations.{*}
    optional    string    body    Annotations of a node pool in key-value pairs
  --metadata.creationTimestamp
    optional    string    body    Creation time.
  --metadata.resourceVersion
    optional    integer    body    **Definition** 
    Timestamp of the last update time of a node pool 
    **Constraints** 
    The value is automatically recorded when a node pool is created and cannot be specified. 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --metadata.uid
    optional    string    body    UID of the node pool. The value is automatically generated after the object is updated. A user-defined value will not take effect.
  --metadata.updateTimestamp
    optional    string    body    Update time.
  --spec.autoscaling.enable
    optional    boolean    body    Whether to enable auto scaling.
  --spec.autoscaling.maxNodeCount
    optional    integer    body    Maximum number of nodes allowed if auto scaling is enabled. This value must be greater than or equal to the value of **minNodeCount** and cannot exceed the maximum number of nodes in the cluster specifications.
  --spec.autoscaling.minNodeCount
    optional    integer    body    Minimum number of nodes allowed if auto scaling is enabled. The value cannot be greater than the maximum number of nodes allowed by the cluster specifications.
  --spec.autoscaling.priority
    optional    integer    body    Weight of a node pool. A node pool with a higher weight has a higher priority during scaling.
  --spec.autoscaling.scaleDownCooldownTime
    optional    integer    body    Interval between two scaling operations, in minutes. During this period, nodes added after a scale-up will not be deleted.
  --spec.autoscaling.scaleDownUnneededTime
    optional    integer    body    **Details**: 
    How long a node should be unneeded before it is eligible for scale in. This parameter specifies the duration during which a node is in the unneeded state before the scale-in operation can be performed. CCE Cluster Autoscaler scales in the node only when the node is not needed for a specified period. This prevents frequent scale-in triggered by temporary resource fluctuations and improves system stability. If this parameter is not specified, the CCE Cluster Autoscaler add-on uses the default time threshold. 
    **Constraints**: 
    None 
    **Options**: 
    0 to 2147483647 
    > Note: If the parameter is set to **-1**, it indicates that the value is empty. 
    
    **Default value**: 
    This parameter is left empty by default.
  --spec.autoscaling.scaleDownUtilizationThreshold
    optional    number    body    **Details**: 
    Scale-in utilization threshold of a node, which is defined by the total CPU or memory resources used by all running pods on the node divided by the total available resources of the node. If the calculated value falls below the specified threshold, the node becomes eligible for scale-in. For example, setting this parameter to **0.3** means that if the resource utilization on a node drops below 30%, the node will be scaled in. If this parameter is not specified, the CCE Cluster Autoscaler add-on will use the default utilization threshold. 
    **Constraints**: 
    None 
    **Options**: 
    0 to 1 
    > Note: If the parameter is set to **-1**, it indicates that the value is empty. 
    
    **Default value**: 
    This parameter is left empty by default.
  --spec.customSecurityGroups.[N]
    optional    array<string>    body    Custom security group settings for a node pool. New nodes scaled out in a node pool can be bound to a specified security group.
    
    - Specifying no security group ID will add the new nodes to the default security group of the worker nodes.
    
    - Specifying a valid security group ID will put new nodes in that security group.
    
    - When specifying a security group, do not modify the rules of the port on which CCE running depends.[ For details, see [How Do I Harden the Automatically Created Security Group Rules for CCE Cluster Nodes](https://support.huaweicloud.com/en-us/cce_faq/cce_faq_00265.html).](tag:hws)[ For details, see [How Do I Harden the Automatically Created Security Group Rules for CCE Cluster Nodes](https://support.huaweicloud.com/intl/en-us/cce_faq/cce_faq_00265.html).](tag:hws_hk)
  --spec.extensionScaleGroups.[N].metadata.name
    optional    string    body    **Details**: 
    Name of an extended scaling group 
    **Constraints**: 
    The value cannot be **default**. 
    **Options**: 
    Enter 1 to 56 characters starting with a lowercase letter and ending with a lowercase letter or digit. Only digits, lowercase letters, and hyphens (-) are allowed. 
    **Default value**: 
    N/A
  --spec.extensionScaleGroups.[N].metadata.uid
    optional    string    body    **Definition** 
    Extended scaling group UUID. 
    **Constraints** 
    - The value is automatically generated when the node pool is created. A user-defined value will not take effect. 
    - If this parameter is specified when a node pool is updated, the specified scaling group is updated. 
    - If this parameter is not specified when a node pool is updated, the current scaling group will be deleted, and a new scaling group will be created. 
    
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --spec.extensionScaleGroups.[N].spec.autoscaling.enable
    optional    boolean    body    Whether to enable auto scaling for a scaling group. This function is disabled by default.
  --spec.extensionScaleGroups.[N].spec.autoscaling.extensionPriority
    optional    integer    body    Priority of a scaling group. If no value is specified for this parameter, it defaults to **0**. A higher value indicates a greater priority.
  --spec.extensionScaleGroups.[N].spec.autoscaling.maxNodeCount
    optional    integer    body    Maximum number of nodes that can be retained in a scaling group during auto scaling. The value must be greater than or equal to that of **minNodeCount**, and can neither be greater than the maximum number of nodes allowed by the cluster nor the maximum number of nodes in the node pool
  --spec.extensionScaleGroups.[N].spec.autoscaling.minNodeCount
    optional    integer    body    Minimum number of nodes in a scaling group during auto scaling. The value must be greater than **0**.
  --spec.extensionScaleGroups.[N].spec.az
    optional    string    body    AZ of a node. If this parameter is not specified or left blank, the default scaling group configurations take effect.
  --spec.extensionScaleGroups.[N].spec.capacityReservationSpecification.id
    optional    string    body    Private pool ID. The parameter value can be ignored when **preference** is set to **none**.
  --spec.extensionScaleGroups.[N].spec.capacityReservationSpecification.preference
    optional    string    body    Capacity of a private storage pool. If the value is **none**, the capacity reservation is not specified. If the value is **targeted**, the capacity reservation is specified. In this case, the ID cannot be left blank.
  --spec.extensionScaleGroups.[N].spec.flavor
    optional    string    body    Node flavor
  --spec.initialNodeCount
    optional    integer    body    Initial number of nodes for the node pool. When queried, the value is the number of target nodes in the node pool.
  --spec.labelPolicyOnExistingNodes
    optional    string    body    **Definition**: 
    Label synchronization policy of existing nodes. 
    **Constraints**: 
    N/A 
    **Options**: 
    - **ignore**: The labels of existing nodes in a node pool will not be updated synchronously. 
    - **refresh**: The labels of existing nodes in a node pool will be updated synchronously. 
    
    **Default value**: 
    refresh
  --spec.nodeManagement.serverGroupReference
    optional    string    body    **Details**: 
    A cloud server group ID. If this parameter is specified, the cloud server group will be associated with the target node pool, and all nodes in the node pool will be created in this cloud server group. After a cloud server group is associated with a node pool, the number of nodes in the node pool cannot exceed the number of cloud servers that can be added to the cloud server group, or the node pool cannot be scaled out. 
    > - After a cloud server group is associated with a node pool, the cloud servers added to the cloud server group will be distributed in strict accordance with the affinity policy and the maximum number of nodes in the node pool will be limited. The anti-affinity capabilities are available during cloud server creation on ECS. If your goal is to enhance service reliability by distributing cloud servers across different hosts and you do not want the number of nodes to be restricted by cloud server groups, you are advised not to associate cloud server groups with any node pools. 
    > - A cloud server group can be disassociated from the node pool. After the change, the existing nodes will remain in the original cloud server group, and no new nodes will be added to the cloud server group. If the node pool is empty, you can associate a new cloud server group with the node pool or change the associated cloud server group. 
    
    **Constraints**: 
    If a cloud server group is specified, the number of nodes in the node pool cannot exceed the group quota. 
    **Options**: 
    - If this parameter is not specified or left blank, the cloud server group will be disassociated from the node pool. 
    - A cloud server group ID: The cloud server group associated with the node pool will be changed to a specified one. 
    
    **Default value**: 
    N/A
  --spec.nodeTemplate.az
    optional    string    body    **Definition** 
    AZ where the node to be created is located. You need to specify the AZ name. Random AZs will not be allocated to the nodes created using APIs. 
    [For details about AZs supported by CCE, see [Regions and Endpoints](https://console.huaweicloud.com/en-us/apiexplorer/#/endpoint/CCE).](tag:hws) 
    [For details about AZs supported by CCE, see [Regions and Endpoints](https://console-intl.huaweicloud.com/apiexplorer/#/endpoint/CCE).](tag:hws_hk) 
    **Constraints** 
    When you are creating a node pool and configuring a scaling group, this parameter cannot be set to **random**. 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --spec.nodeTemplate.billingMode
    optional    integer    body    **Definition** 
    Billing mode of a node 
    **Constraints** 
    N/A 
    **Range** 
    - **0**: pay-per-use 
    [- **1**: yearly/monthly](tag:hws,hws_hk) 
    [- **2**: (Deprecated) yearly/monthly billing with auto payment enabled](tag:hws,hws_hk) 
    
    **Default Value** 
    0
  --spec.nodeTemplate.configurationsOverride.[N].configurations.[N].name
    optional    string    body    **Definition**: 
    Component configuration parameters. 
    
    [For details about the components and parameters that can be configured for the current cluster, see [Modifying CCE Cluster Configurations](https://support.huaweicloud.com/en-us/usermanual-cce/cce_10_0213.html). For details about the components and parameters that can be configured for the current node pool, see [Modifying Node Pool Configurations](https://support.huaweicloud.com/en-us/usermanual-cce/cce_10_0652.html).](tag:hws) 
    [For details about the components and parameters that can be configured for the current cluster, see [Modifying CCE Cluster Configurations](https://support.huaweicloud.com/intl/en-us/usermanual-cce/cce_10_0213.html). For details about the components and parameters that can be configured for the current node pool, see [Modifying Node Pool Configurations](https://support.huaweicloud.com/intl/en-us/usermanual-cce/cce_10_0652.html).](tag:hws_hk) 
    **Constraints**: 
    If you specify a component or parameter that is not supported, the configuration item will be ignored. 
    **Options**: 
    N/A 
    **Default value**: 
    N/A
  --spec.nodeTemplate.configurationsOverride.[N].configurations.[N].value
    optional    object    body    **Definition**: 
    Component configuration parameters. 
    
    [For details about the components and parameters that can be configured for the current cluster, see [Modifying CCE Cluster Configurations](https://support.huaweicloud.com/en-us/usermanual-cce/cce_10_0213.html). For details about the components and parameters that can be configured for the current node pool, see [Modifying Node Pool Configurations](https://support.huaweicloud.com/en-us/usermanual-cce/cce_10_0652.html).](tag:hws) 
    [For details about the components and parameters that can be configured for the current cluster, see [Modifying CCE Cluster Configurations](https://support.huaweicloud.com/intl/en-us/usermanual-cce/cce_10_0213.html). For details about the components and parameters that can be configured for the current node pool, see [Modifying Node Pool Configurations](https://support.huaweicloud.com/intl/en-us/usermanual-cce/cce_10_0652.html).](tag:hws_hk) 
    **Constraints**: 
    If you specify a component or parameter that is not supported, the configuration item will be ignored. 
    **Options**: 
    N/A 
    **Default value**: 
    N/A
  --spec.nodeTemplate.configurationsOverride.[N].name
    optional    string    body    Component name.
  --spec.nodeTemplate.count
    optional    integer    body    **Definition** 
    Number of nodes that can be created at a time 
    **Constraints** 
    - This parameter can be left empty when it is used for a node pool. 
    - This parameter is not returned during node pool creation or updates. 
    - This parameter is mandatory during node creation. 
    
    **Range** 
    Positive integers that are greater than or equal to 1 and less than or equal to the maximum limit 
    **Default Value** 
    N/A
  --spec.nodeTemplate.dataVolumes.[N].cluster_id
    optional    string    body    ID of the storage pool used by the ECS system disk. This field is used only for DeC clusters, which functions as **dssPoolID**, that is, the ID of the DSS storage pool.
    
    [To obtain the value, see the **ID** field in the [API used to obtain details of a DSS storage pool](https://support.huaweicloud.com/en-us/api-dss/dss_02_1001.html).](tag:hws)
    [To obtain the value, see the **ID** field in the [API used to obtain details of a DSS storage pool](https://support.huaweicloud.com/intl/en-us/api-dss/dss_02_1001.html).](tag:hws_hk)
  --spec.nodeTemplate.dataVolumes.[N].cluster_type
    optional    string    body    Storage class of the cloud server system disk. The value is always **dss**. This field is used only for DeC clusters.
  --spec.nodeTemplate.dataVolumes.[N].extendParam.{*}
    optional    object    body    **Definition**
    Extended disk parameters, defined in **extendparam** in the API used to create an ECS.
    [For details, see [extendparam Field Description for Creating Disks](https://support.huaweicloud.com/en-us/api-ecs/en-us_topic_0167957246.html#section8).](tag:hws)
    [For details, see [extendparam Field Description for Creating Disks](https://support.huaweicloud.com/intl/en-us/api-ecs/en-us_topic_0167957246.html#section8).](tag:hws_hk)
    
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --spec.nodeTemplate.dataVolumes.[N].hw:passthrough
    optional    boolean    body    - Pay attention to this field if your ECS is SDI-compliant. If the value of this field is **true**, an SCSI disk will be created.
    - If the node pool type is **ElasticBMS**, this field must be set to **true**.
    - If a node specification involves local disks and EVS disks at the same time, set the disk initialization parameters. For details, see [Attaching Disks to a Node](node_storage_example.xml).
  --spec.nodeTemplate.dataVolumes.[N].iops
    optional    integer    body    When the disk type is GPSSD2 or ESSD2, parameter iops must be configured.
    > - Pay-per-use
    > - For details, see [Disk Types and Performance](https://support.huaweicloud.com/intl/en-us/productdesc-evs/en-us_topic_0014580744.html).
  --spec.nodeTemplate.dataVolumes.[N].metadata.__system__cmkid
    optional    string    body    CMK ID, which indicates encryption in **metadata**. This field is used with **__system__encrypted**.
  --spec.nodeTemplate.dataVolumes.[N].metadata.__system__encrypted
    optional    string    body    Whether the EVS disk is encrypted. The value **0** indicates that the EVS disk is not encrypted, and the value **1** indicates that the EVS disk is encrypted.
    
    If this parameter is not specified, EVS disks will not be encrypted by default.
  --spec.nodeTemplate.dataVolumes.[N].size
    optional    integer    body    **Definition** Disk size, in GiB 
    **Constraints** N/A 
    **Range** 
    - System disk: 40 to 1024 
    [- Value range for data disks: 100 to 32768](tag:sbc,hk_sbc,ctc,cmcc,g42,tm,hk_tm,hk_g42,hcso) 
    [- Value range for the first data disk: 20 to 32768 (When **storage** is not specified, this value range becomes 100 to 32768.)](tag:hws,hws_hk) 
    [- Value range for the first data disk: 100 to 32768](tag:hcs) 
    [- Value range for other data disks: 10 to 32768 (When **storage** is not specified, this value range becomes 100 to 32768.)](tag:hws,hws_hk,hcs) 
    [> For clusters of v1.28 and later, the value range of the system disk size can be 20 to 1024.](tag:hws,hws_hk) 
    
    **Default Value** N/A
  --spec.nodeTemplate.dataVolumes.[N].throughput
    optional    integer    body    When the disk type is GPSSD2, parameter throughput must be configured.
    > - Pay-per-use
    > - For details, see [Disk Types and Performance](https://support.huaweicloud.com/intl/en-us/productdesc-evs/en-us_topic_0014580744.html).
  --spec.nodeTemplate.dataVolumes.[N].volumetype
    optional    string    body    Disk type. For details about possible values, see the description of the **root_volume** parameter in the API used to create an ECS in the ECS API reference.
    
    - **SAS**: high I/O disk
    - **SSD**: ultra-high I/O disk
    - **SATA**: common I/O disk SATA disks have been removed from EVS. You can find them attached only on existing nodes.
    [- **ESSD2**: Extreme SSD V2 disk](tag:hws)
    [- **GPSSD2**: General Purpose SSD V2 disk](tag:hws)
  --spec.nodeTemplate.dedicatedHostId
    optional    string    body    **Definition** 
    ID of the DeH to which nodes will be scheduled 
    **Constraints** 
    This parameter is not supported when you add a node during node pool creation. 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --spec.nodeTemplate.ecsGroupId
    optional    string    body    **Definition** 
    ECS group ID. If this parameter is specified, nodes will be created in the specific ECS group. 
    **Constraints** 
    This configuration does not take effect during node pool creation or updates. To ensure that all nodes in a node pool are in the same ECS group, configure **nodeManagement** in the node pool. 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --spec.nodeTemplate.extendParam.DockerLVMConfigOverride
    optional    string    body    Docker data disk configuration item. (This parameter has been discarded. Use the **storage** field instead.) Example default configuration:
    
    ```
    "DockerLVMConfigOverride":"dockerThinpool=vgpaas/90%VG;kubernetesLV=vgpaas/10%VG;diskType=evs;lvType=linear"
    ```
    
    By default, if no VD disk is available, an error occurs because the data disk fails to be found. Set **diskType** based on the actual drive letter type.
    The following fields are included:
      - **userLV** (optional): size of the user space, for example, **vgpaas/20%VG**.
      - **userPath** (optional): mount path of the user space, for example, **/home/wqt-test**.
      - **diskType**: disk type. Currently, only **evs**, **hdd**, and **ssd** are supported.
      - **lvType**: type of a logic volume. The value can be **linear** or **striped**.
      - **dockerThinpool**: Docker space size, for example, **vgpaas/60%VG**.
      - **kubernetesLV**: kubelet space size, for example, **vgpaas/20%VG**.
  --spec.nodeTemplate.extendParam.agency_name
    optional    string    body    Specifies the IAM agency name.
    
    An agency is created by a tenant administrator on IAM to provide temporary credentials for CCE nodes to access cloud services.
  --spec.nodeTemplate.extendParam.alpha.cce/NodeImageID
    optional    string    body    **Definition**:
    Private image ID of a node, which is obtained from the IMS console. This parameter is required when private images are used. 
    **Constraints**:
    N/A
    [> - If the **securityReinforcementType** parameter in **extendParam** is set to **cybersecurity**, security hardening will be enabled for the node. In this case, the node OS must be Huawei Cloud EulerOS 2.0.](tag:hws)
    
    **Range**:
    N/A 
    **Default Value**:
    N/A
  --spec.nodeTemplate.extendParam.alpha.cce/postInstall
    optional    string    body    Post-installation script.
    > The input value must be Base64-encoded. (Command: echo -n "Content to be encoded" | base64)
  --spec.nodeTemplate.extendParam.alpha.cce/preInstall
    optional    string    body    Pre-installation script.
    > The input value must be Base64-encoded. (Command: echo -n "Content to be encoded" | base64)
  --spec.nodeTemplate.extendParam.chargingMode
    optional    integer    body    Billing mode of a node. This parameter has been deprecated. Use the **billingMode** parameter in **NodeSpec**.
  --spec.nodeTemplate.extendParam.containerBaseSize
    optional    integer    body    **Details**: 
    Available disk space of a single container on a node (unit: G). 
    For details about how to allocate the space for the container runtime, see [Space Allocation of a Data Disk](cce_01_0341.xml).
    **Constraints**: 
    - When Device Mapper is used, it is recommended that **containerBaseSize** be set to a value less than or equal to 80 GiB. If the value is too large, the container runtime may fail to be started due to long initialization. If there are special requirements for the container disk space, you can mount an external or local storage device. In new versions, the Device Mapper mode is used only by BMSs in the same resource pool and is being deprecated. 
    - The **containerBaseSize** setting takes effect only on nodes running EulerOS[ or Huawei Cloud EulerOS 2.0](tag:hws,hws_hk,ctc,cmcc) in clusters of the new version (v1.23.14-r0, v1.25.9-r0, v1.27.6-r0, v1.28.4-r0 or later). 
    - This parameter cannot be updated when a node pool is being updated. 
    
    **Options**: 
    10 to 500 
    **Default value**: 
    If the value is not specified or is set to 0, the default value is used. 
    - The default value is **10** in Device Mapper mode. 
    - In OverlayFS mode, the available space of a single container is not limited by default.
  --spec.nodeTemplate.extendParam.dockerBaseSize
    optional    integer    body    **Definition** 
    Available disk space of a single container on a node (unit: G). 
    This parameter has been deprecated. Use **containerBaseSize**. For details about how to allocate the space for the container runtime, see [Data Disk Space Allocation](cce_01_0341.xml). 
    **Constraints** 
    - When Device Mapper is used, it is recommended that **dockerBaseSize** be set to a value less than or equal to 80 GiB. If the value is too large, the container runtime may fail to be started due to long initialization. If there are special requirements for the container disk space, you can mount external or local storage. 
    - **dockerBaseSize** takes effect only on nodes running EulerOS[ or Huawei Cloud EulerOS 2.0](tag:hws,hws_hk,ctc,cmcc) in clusters of v1.19.16-r0, v1.21.3-r0, v1.23.3-r0, or later.
    
    **Range** 
    10 to 500 
    **Default Value** 
    If the value is not specified or is set to **0**, the default value is used. 
    - The default value is **10** in Device Mapper mode. 
    - In OverlayFS mode, no fixed upper limit is imposed on the available space of a single container.
  --spec.nodeTemplate.extendParam.ecs:performancetype
    optional    string    body    **Definition** 
    Type of an ECS flavor. This field is returned in the response. 
    **Constraints** 
    N/A 
    **Range**:
    Refer to the description of the **ecs:performancetype** parameter in "Listing Flavor Details and Extended Information" of the ECS API Reference to understand the ECS flavor types.
    [For details, see [Querying Details About Flavors and Extended Flavor Information](https://support.huaweicloud.com/en-us/api-ecs/en-us_topic_0020212656.html)](tag:hws)
    [For details, see [Listing Flavor Details and Extended Information](https://support.huaweicloud.com/intl/en-us/api-ecs/en-us_topic_0020212656.html)](tag:hws_hk)
  --spec.nodeTemplate.extendParam.init-node-password
    optional    string    body    **Definition** 
    Node password. If this parameter is used only in a response, asterisks (*) are displayed. It is not returned in the responses related to node pools. 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --spec.nodeTemplate.extendParam.isAutoPay
    optional    string    body    Whether to deduct fees automatically.
    
    - **true**: Enable automatic fee deduction.
    - **false**: Do not enable automatic fee deduction.
    
    > This field is valid when **billingMode** is set to **1** or **2** (discarded). If not specified when **billingMode** is set to **1**, auto fee deduction is not enabled. (Discarded: If not specified when **billingMode** is set to **2**, auto fee deduction is enabled.)
  --spec.nodeTemplate.extendParam.isAutoRenew
    optional    string    body    Whether auto renewal is enabled.
    - **true**: Auto renewal is enabled.
    - **false**: Auto renewal is not enabled.
    > This field is valid when **billingMode** is set to **1** or **2** (discarded). If not specified, auto renewal is not enabled.
  --spec.nodeTemplate.extendParam.kubeReservedMem
    optional    integer    body    Reserved memory of nodes, reserved values for kubernetes components.
  --spec.nodeTemplate.extendParam.marketType
    optional    string    body    **Details**:
    When creating a spot ECS, this parameter should be set to **spot**. 
    **Constraints**: This parameter is valid only when **billingMode** is set to **0**. 
    **Options**: 
    N/A 
    **Default value**:
    N/A
  --spec.nodeTemplate.extendParam.maxPods
    optional    integer    body    Maximum number of pods that can be created on a node, including the default system pods. Typically, the value ranges from 16 to 256. For nodes using secure runtime v2 (kuasar-vmm), the value ranges from 16 to 1024.
    
    This limit prevents the node from being overloaded of pods.
    
    The number of pods that can be created on a node is determined by multiple parameters. For details, see [Maximum Number of Pods That Can Be Created on a Node](maxPods.xml).
  --spec.nodeTemplate.extendParam.nicMultiqueue
    optional    string    body    - Number of ENI queues. Example setting:
    
    ```
    "[{\"queue\":4}]"
    ```
    
    The following fields are included:
    - **queue**: number of ENI queues.
    - This field can be configured only for BMS nodes in a CCE Turbo cluster.
    - Supported proportions are {"1":128, "2":92, "4":92, "8":32, "16":16, "28":9}. That is, if there is one queue, a maximum of 128 ENIs can be bound. If there are two queues, a maximum of 92 ENIs can be bound for two queues.
    - A larger number of ENI queues indicates higher performance but fewer ENIs can be bound. The queue settings cannot be changed after the node pool is created.
  --spec.nodeTemplate.extendParam.nicThreshold
    optional    string    body    - ENI pre-binding thresholds. Example setting:
    ```
    "0.3:0.6"
    ```
      - Low threshold (L): determines the minimum number of pre-bound ENIs (Min). Formula: Min = Total number of ENIs of the node x L
      - High threshold (H): determines the maximum number of pre-bound ENIs (Max). Formula: Max = Total number of ENIs of the node x H
      - Number of ENIs bound to a BMS node (B) and number of ENIs being used by pods (U): U + Min < B < U + Max
      - If the number of pre-bound ENIs on a BMS node is smaller than the minimum allowed, the system will bind more ENIs to make the numbers equal.
      - If the number of pre-bound ENIs on a BMS node is larger than the maximum allowed, the system periodically unbinds ENIs (about every 2 minutes) to make the numbers equal.
      - Both the thresholds are one-decimal-place values ranging from 0.0 to 1.0. The low threshold must be smaller than or equal to the high one.
    - This field can be configured only for BMS nodes in a CCE Turbo cluster.
    - Pre-binding ENIs can speed up workload creation but occupies IP addresses.
  --spec.nodeTemplate.extendParam.offloadNode
    optional    string    body    Whether the node belongs to a CCE Turbo cluster.
  --spec.nodeTemplate.extendParam.orderID
    optional    string    body    **Definition** 
    Order ID 
    **Constraints** 
    This parameter is included in the responses only during node creation if the node is billed on a yearly/monthly basis with auto payment enabled. It is not returned in the responses related to node pools. 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --spec.nodeTemplate.extendParam.periodNum
    optional    integer    body    Subscription duration. The value can be:
    - If **periodType** is **month**, the value ranges from **1** to **9**.
    - If **periodType** is **year**, the value is **1**.
    > This field is valid and mandatory when **billingMode** is set to **1** or **2** (discarded).
  --spec.nodeTemplate.extendParam.periodType
    optional    string    body    - **month**: The unit is month.
    - **year**: The unit is year.
    > This field is valid and mandatory only when **billingMode** is set to **1** (yearly/monthly billing) or **2** (yearly/monthly billing with auto renewal enabled) (discarded).
  --spec.nodeTemplate.extendParam.productID
    optional    string    body    **Definition** 
    Product ID 
    **Constraints** 
    This parameter is included in the responses if the node is billed on a yearly/monthly basis with auto payment enabled or the node pool is billed on a yearly/monthly basis. 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --spec.nodeTemplate.extendParam.publicKey
    optional    string    body    **Definition** 
    Public key of a node, which is used for SSH key login 
    **Constraints** 
    - This parameter is invalid if you use a key pair to log in to the node. 
    - This parameter cannot be configured during node pool creation and updates. 
    
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --spec.nodeTemplate.extendParam.securityReinforcementType
    optional    string    body    **Details**: 
    Security hardening type of a node. DJCP 2.0 level 3 security hardening can only be performed on Huawei Cloud EulerOS 2.0 images. DJCP checks identity authentication, access control, security audit, intrusion prevention, and malicious code prevention and hardens security. [For details, see [Overview of Huawei Cloud EulerOS 2.0 Images Based on DJCP 2.0 Level 3 Security Hardening](https://support.huaweicloud.com/en-us/productdesc-hce/hce_sec_0001.html).](tag:hws) 
    If this parameter is not specified, the original value is used. For example, If security hardening has been set up for a Huawei Cloud EulerOS 2.0 image and you do not specify this parameter when updating a node pool, the security hardening configuration will remain unchanged. To remove the security hardening configuration, set this parameter to **null**. 
    **Constraints**: 
    None 
    **Options**: 
    - Empty: Security hardening is not enabled. 
    - **cybersecurity**: Security hardening is enabled. 
    
    **Default value**: 
    N/A
  --spec.nodeTemplate.extendParam.serverMetadataHttpTokens
    optional    string    body    **Details**:
    Specifies whether the token is optional. The default value is optional.
    **Constraints**:
    N/A
    **Options**:
    - optional：The token is optional.
    - required：The token is required, which means IMDS v1 is disabled and IMDS v2 is enabled.
    
    **Default value**:
    optional
  --spec.nodeTemplate.extendParam.spotPrice
    optional    string    body    **Details**: 
    The highest price per hour a user accepts for a spot ECS 
    **Constraints**: 
    - This parameter takes effect only when **billingMode** is set to **0** and **marketType** is set to **spot**. 
    - When **billingMode** is set to **0** and **marketType** is set to **spot**, if **spotPrice** is not specified, the pay-per-use price is used by default. 
    - The **spotPrice** value must be less than or equal to the pay-per-use price and greater than or equal to the ECS market price. 
    
    **Options**: 
    N/A 
    **Default value**: 
    N/A
  --spec.nodeTemplate.extendParam.systemReservedMem
    optional    integer    body    Reserved memory of nodes, reserved values for system components.
  --spec.nodeTemplate.faultDomain
    optional    string    body    **Definition** 
    Cloud server failure domain. Nodes will be created in the fault domain specified by this parameter. 
    **Constraints** 
    You must specify the ID of the ECS to which the fault domain policy applies and enable the fault domain feature. 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --spec.nodeTemplate.flavor
    optional    string    body    **Definition** 
    Node flavors. For details about the node flavors supported by CCE clusters, see [Node Specifications](cce_02_0368.xml). 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --spec.nodeTemplate.hostnameConfig.type
    optional    string    body    Configuration type of the Kubernetes node name. The default value is privateIp.
    
    -  privateIp: The Kubernetes node is named after its IP address.
    -  cceNodeName: The Kubernetes node is named after the CCE node.
    
    > - For a node which is configured using cceNodeName, the name is the same as the Kubernetes node name and the ECS name. The node name cannot be changed. If the ECS name is changed on the ECS console, the node name will retain unchanged after ECS synchronization.
    > - For a node which is configured using cceNodeName, to avoid a conflict between Kubernetes nodes, the system automatically adds a suffix to each node name. The suffix is in the format of A hyphen (-) Five random characters. The value of the random characters is a lowercase letter or a digit ranging from 0 to 9.
  --spec.nodeTemplate.initializedConditions.[N]
    optional    array<string>    body    **Definition** 
    Custom initialization flag, which is left empty by default. 
    
    Before CCE nodes are initialized, **node.cloudprovider.kubernetes.io/uninitialized** is added to the nodes to prevent pods from being scheduled to these nodes. When creating a node, you can configure the **initializedConditions** parameter to control the taint removal time. By default, the timeout period is not configured. 
    
    Example: 
    1. Create a node and add **"initializedConditions": ["CCEInitial", "CustomedInitial"]**. 
    2. After custom initialization is complete, CCE will call a Kubernetes API (for example, **PATCH /v1/nodes/{node_ip}/status**) to update the node **conditions** and add two flags whose **type** values are **CCEInitial** and **CustomedInitial**, respectively, and both **status** values are **True**. 
    ``` 
    status: 
      conditions: 
      - type: CCEInitial 
        status: 'True' 
      - type: CustomedInitial 
        status: 'True' 
    ``` 
    3. CCE polls **status.Conditions** of nodes to check whether there are **conditions** whose **type** is **CCEInitial** or **CustomedInitial**. If such conditions exist and their statuses are **True**, the node initialization is complete and the initialization taint will be removed. 
    4. **initializedConditions** allows you to configure a timeout interval during node creation. For example, **"initializedConditions": ["CCEInitial:15m", "CustomedInitial:15m"]** indicates that the timeout interval is 15 minutes. After the timeout interval is reached, the initialization conditions will be automatically ignored and the initialization taint will be removed when CCE polls the node. 
    
    **Constraints** 
    - The timeout interval in **initializedConditions** ranges from 1 to 99 in the unit of seconds. 
    - Each value must be between 1 and 20 characters long and can only contain letters and digits. 
    - The maximum number of flags cannot exceed 2. 
    - The unit of the timeout interval is minute (m).
  --spec.nodeTemplate.isStatic
    optional    boolean    body    **Definition** 
    Whether the node is an accepted node 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --spec.nodeTemplate.k8sTags.{*}
    optional    string    body    **Definition** 
    Defined in key-value pairs. 
    - **Key**: The key must contain 1 to 63 characters that start and end with a letter or digit. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed. A DNS subdomain can be prefixed to a key, for example, **example.com/my-key**, and contain a maximum of 253 characters. 
    - **Value**: The value can be left empty or contain 1 to 63 characters that start and end with a letter or digit. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed. 
    When creating a node, you can specify an initial value for this field, and this field is not returned during query. When creating a node pool, you can specify an initial value in the node template, and this field is returned during query. In other scenarios, this field is not returned during query.
    
    Example: 
    ``` 
    "k8sTags": { 
      "key": "value" 
    } 
    ``` 
    
    **Constraints** 
    A maximum of 20 key-value pairs is allowed.
  --spec.nodeTemplate.login.removeSSHKey
    optional    boolean    body    **Definition** 
    Whether to remove the key pair login setting of a node pool during the node pool update 
    **Constraints** 
    This parameter is supported only during node pool updates. If it is set to **true**, no SSH key can be specified. 
    **Range** 
    N/A 
    **Default Value** 
    false
  --spec.nodeTemplate.login.removeUserPassword
    optional    boolean    body    **Definition** 
    Whether to remove the password login setting of a node pool during the node pool update 
    **Constraints** 
    This parameter is supported only during node pool updates. If it is set to **true**, no user password can be specified. 
    **Range** 
    N/A 
    **Default Value** 
    false
  --spec.nodeTemplate.login.sshKey
    optional    string    body    **Details**:
    Name of the key pair used for login
    **Constraints**:
    None
    **Options**:
    N/A
    **Default value**:
    N/A
  --spec.nodeTemplate.login.userPassword.password
    optional    string    body    If a username and a password are used to create a node, this field is shielded in the response body.
    A password must meet the following complexity requirements:
    - Contains 8 to 26 characters.
    - Contains at least three of the following character types: uppercase letters, lowercase letters, digits, and special characters (!@$%^-_=+[{}]:,./?~#*)
    - Cannot contain the username or the username spelled backwards.
    The **password** field must be salted during node creation. For details, see [Adding a Salt in the password Field When Creating a Node](add-salt.xml).
  --spec.nodeTemplate.login.userPassword.username
    optional    string    body    Login account. Defaults to **root**.
  --spec.nodeTemplate.nodeNameTemplate.nodeNamePrefix
    optional    string    body    **Definition** 
    Node name prefix. If this parameter is left empty or set to the default value, no prefix will be added to the node name. 
    **Constraints** 
    Only lowercase letters, digits, hyphens (-), and periods (.) are allowed. The value must start with a lowercase letter and comply with the DNS subdomain naming rules defined in [RFC 1123](https://tools.ietf.org/html/rfc1123). 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --spec.nodeTemplate.nodeNameTemplate.nodeNameSuffix
    optional    string    body    **Definition** 
    Node name suffix. If this parameter is left empty or set to the default value, no suffix will be added to the node name. 
    **Constraints** 
    Only lowercase letters, digits, hyphens (-), and periods (.) are allowed. The suffix must end with a lowercase letter or digit and comply with the DNS subdomain naming rules defined in [RFC 1123](https://tools.ietf.org/html/rfc1123). 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --spec.nodeTemplate.nodeNicSpec.extNics.[N].fixedIps.[N]
    optional    array<string>    body    **Definition** 
    The IP address of a primary network interface is specified using **fixedIps**. The number of IP addresses cannot be greater than the number of created nodes. 
    **Constraints** 
    - Either **fixedIps** or **ipBlock** can be specified. 
    - **fixedIps** cannot be specified for extended network interfaces. 
    - This parameter cannot be configured during node pool creation. 
    - This parameter is not present in the responses related to node pools.
  --spec.nodeTemplate.nodeNicSpec.extNics.[N].ipBlock
    optional    string    body    **Definition** 
    CIDR format of the IP address range of the primary network interface. The IP address of a created node falls in this range. 
    **Constraints** 
    - Either **fixedIps** or **ipBlock** can be specified. 
    - This parameter cannot be configured during node pool creation. 
    - This parameter is not present in the responses related to node pools. 
    
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --spec.nodeTemplate.nodeNicSpec.extNics.[N].subnetId
    optional    string    body    ID of the subnet to which the NIC belongs. If **subnetId** is not specified when creating the primary NIC, the cluster subnet is used. When creating a secondary NIC, you must specify **subnetId**.
  --spec.nodeTemplate.nodeNicSpec.extNics.[N].subnetList.[N]
    optional    array<string>    body    **Definition**: 
    Network ID list of the subnet where the network interface resides. Multiple subnets can be configured for a node pool. 
    **Constraints**: 
    A maximum of 20 subnets can be configured
  --spec.nodeTemplate.nodeNicSpec.primaryNic.fixedIps.[N]
    optional    array<string>    body    **Definition** 
    The IP address of a primary network interface is specified using **fixedIps**. The number of IP addresses cannot be greater than the number of created nodes. 
    **Constraints** 
    - Either **fixedIps** or **ipBlock** can be specified. 
    - **fixedIps** cannot be specified for extended network interfaces. 
    - This parameter cannot be configured during node pool creation. 
    - This parameter is not present in the responses related to node pools.
  --spec.nodeTemplate.nodeNicSpec.primaryNic.ipBlock
    optional    string    body    **Definition** 
    CIDR format of the IP address range of the primary network interface. The IP address of a created node falls in this range. 
    **Constraints** 
    - Either **fixedIps** or **ipBlock** can be specified. 
    - This parameter cannot be configured during node pool creation. 
    - This parameter is not present in the responses related to node pools. 
    
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --spec.nodeTemplate.nodeNicSpec.primaryNic.subnetId
    optional    string    body    ID of the subnet to which the NIC belongs. If **subnetId** is not specified when creating the primary NIC, the cluster subnet is used. When creating a secondary NIC, you must specify **subnetId**.
  --spec.nodeTemplate.nodeNicSpec.primaryNic.subnetList.[N]
    optional    array<string>    body    **Definition**: 
    Network ID list of the subnet where the network interface resides. Multiple subnets can be configured for a node pool. 
    **Constraints**: 
    A maximum of 20 subnets can be configured
  --spec.nodeTemplate.offloadNode
    optional    boolean    body    **Definition** 
    Whether the node belongs to a CCE Turbo cluster 
    **Constraints** 
    This parameter is not supported when you add a node during node pool creation. 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --spec.nodeTemplate.os
    optional    string    body    **Definition** 
    OS type of a node. For details about the supported OSs, see [Node OSs](node-os.xml). 
    **Constraints** 
    - If this parameter is not specified when you create a node, CCE automatically selects an OS version supported by the cluster version. 
    - If the selected OS is not supported by the current cluster version, it will be automatically replaced with a supported OS of the same series. 
    - If the **alpha.cce/NodeImageID** parameter in **extendParam** is specified during node creation, the node will use private images. In this case, this parameter is optional. 
    [- If the **securityReinforcementType** parameter in **extendParam** is set to **cybersecurity** during node creation, security hardening will be enabled for the node. In this case, the node OS must be Huawei Cloud EulerOS 2.0. If no private image is configured, this parameter must be set to **Huawei Cloud EulerOS 2.0**. If a private image is configured and the private image uses Huawei Cloud EulerOS 2.0, this parameter is optional.](tag:hws) 
    
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --spec.nodeTemplate.partition
    optional    string    body    **Definition** 
    Zone that a node belongs to. It can be the central cloud[ or an [edge site](https://support.huaweicloud.com/en-us/usermanual-cloudpond/ies_02_0401.html).](tag:hws)[ or an [edge site](https://support.huaweicloud.com/intl/en-us/usermanual-cloudpond/ies_02_0401.html).](tag:hws_hk) 
    **Constraints** 
    This field can be specified only for CCE Turbo clusters that support distributed clouds. 
    **Range** 
    - **center**: central cloud 
    - AZ ID of the edge site 
    
    **Default Value** 
    N/A
  --spec.nodeTemplate.publicIP.bandwidth.chargemode
    optional    string    body    **Details**: 
    Bandwidth billing mode 
    > - Billed by bandwidth: The billing will be based on the data transmission rate (in Mbps) of public networks. This billing mode is recommended if your bandwidth usage is higher than 10%. 
    > - Billed by traffic: The billing is based on the total amount of data (in GB) transmitted over the public network. This mode is available only when you are creating a pay-per-use node. This billing mode is recommended if your bandwidth usage is lower than 10%. 
    
    **Constraints**: 
    None 
    **Options**: 
    - If this field is not specified, the billing is based on bandwidth. 
    - If the field value is empty, the billing is based on bandwidth. 
    - If the field is set to **bandwidth**, the billing is based on bandwidth
    - If the field value is **traffic**, the billing is based on traffic. 
    - If the value is out of the preceding options, the cloud server will fail to be created. 
    
    **Default value**: 
    N/A
  --spec.nodeTemplate.publicIP.bandwidth.sharetype
    optional    string    body    **Details**: 
    Bandwidth sharing type. Dedicated bandwidth is supported only. **PER** specifies dedicated bandwidth. 
    **Constraints**: 
    None 
    **Options**:
    N/A 
    **Default value**: 
    N/A
  --spec.nodeTemplate.publicIP.bandwidth.size
    optional    integer    body    **Details**: 
    Bandwidth size, specified in **bandwidth.size** in the API for assigning an EIP. 
    [For details, see [Assigning an EIP](https://support.huaweicloud.com/en-us/api-eip/eip_api_0001.html).](tag:hws) 
    [For details, see [Assigning an EIP](https://support.huaweicloud.com/intl/en-us/api-eip/eip_api_0001.html).](tag:hws_hk) 
    **Constraints**: 
    None 
    **Options**: 
    N/A 
    **Default value**:
    N/A
  --spec.nodeTemplate.publicIP.iptype
    optional    string    body    **Details**: 
    EIP type, specified in **publicip.type** in the API for assigning an EIP. 
    [For details, see [Assigning an EIP](https://support.huaweicloud.com/en-us/api-eip/eip_api_0001.html).](tag:hws) 
    [For details, see [Assigning an EIP](https://support.huaweicloud.com/intl/en-us/api-eip/eip_api_0001.html).](tag:hws_hk) 
    **Constraints**: 
    None 
    **Options**: 
    N/A 
    **Default value**: 
    N/A
  --spec.nodeTemplate.rootVolume.cluster_id
    optional    string    body    ID of the storage pool used by the ECS system disk. This field is used only for DeC clusters, which functions as **dssPoolID**, that is, the ID of the DSS storage pool.
    
    [To obtain the value, see the **ID** field in the [API used to obtain details of a DSS storage pool](https://support.huaweicloud.com/en-us/api-dss/dss_02_1001.html).](tag:hws)
    [To obtain the value, see the **ID** field in the [API used to obtain details of a DSS storage pool](https://support.huaweicloud.com/intl/en-us/api-dss/dss_02_1001.html).](tag:hws_hk)
  --spec.nodeTemplate.rootVolume.cluster_type
    optional    string    body    Storage class of the cloud server system disk. The value is always **dss**. This field is used only for DeC clusters.
  --spec.nodeTemplate.rootVolume.extendParam.{*}
    optional    object    body    **Definition**
    Extended disk parameters, defined in **extendparam** in the API used to create an ECS.
    [For details, see [extendparam Field Description for Creating Disks](https://support.huaweicloud.com/en-us/api-ecs/en-us_topic_0167957246.html#section8).](tag:hws)
    [For details, see [extendparam Field Description for Creating Disks](https://support.huaweicloud.com/intl/en-us/api-ecs/en-us_topic_0167957246.html#section8).](tag:hws_hk)
    
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --spec.nodeTemplate.rootVolume.hw:passthrough
    optional    boolean    body    - Pay attention to this field if your ECS is SDI-compliant. If the value of this field is **true**, an SCSI disk will be created.
    - If the node pool type is **ElasticBMS**, this field must be set to **true**.
    - If a node specification involves local disks and EVS disks at the same time, set the disk initialization parameters. For details, see [Attaching Disks to a Node](node_storage_example.xml).
  --spec.nodeTemplate.rootVolume.iops
    optional    integer    body    When the disk type is GPSSD2 or ESSD2, parameter iops must be configured.
    > - Pay-per-use
    > - For details, see [Disk Types and Performance](https://support.huaweicloud.com/intl/en-us/productdesc-evs/en-us_topic_0014580744.html).
  --spec.nodeTemplate.rootVolume.metadata.__system__cmkid
    optional    string    body    CMK ID, which indicates encryption in **metadata**. This field is used with **__system__encrypted**.
  --spec.nodeTemplate.rootVolume.metadata.__system__encrypted
    optional    string    body    Whether the EVS disk is encrypted. The value **0** indicates that the EVS disk is not encrypted, and the value **1** indicates that the EVS disk is encrypted.
    
    If this parameter is not specified, EVS disks will not be encrypted by default.
  --spec.nodeTemplate.rootVolume.size
    optional    integer    body    **Definition** Disk size, in GiB 
    **Constraints** N/A 
    **Range** 
    - System disk: 40 to 1024 
    [- Value range for data disks: 100 to 32768](tag:sbc,hk_sbc,ctc,cmcc,g42,tm,hk_tm,hk_g42,hcso) 
    [- Value range for the first data disk: 20 to 32768 (When **storage** is not specified, this value range becomes 100 to 32768.)](tag:hws,hws_hk) 
    [- Value range for the first data disk: 100 to 32768](tag:hcs) 
    [- Value range for other data disks: 10 to 32768 (When **storage** is not specified, this value range becomes 100 to 32768.)](tag:hws,hws_hk,hcs) 
    [> For clusters of v1.28 and later, the value range of the system disk size can be 20 to 1024.](tag:hws,hws_hk) 
    
    **Default Value** N/A
  --spec.nodeTemplate.rootVolume.throughput
    optional    integer    body    When the disk type is GPSSD2, parameter throughput must be configured.
    > - Pay-per-use
    > - For details, see [Disk Types and Performance](https://support.huaweicloud.com/intl/en-us/productdesc-evs/en-us_topic_0014580744.html).
  --spec.nodeTemplate.rootVolume.volumetype
    optional    string    body    Disk type. For details about possible values, see the description of the **root_volume** parameter in the API used to create an ECS in the ECS API reference.
    
    - **SAS**: high I/O disk
    - **SSD**: ultra-high I/O disk
    - **SATA**: common I/O disk SATA disks have been removed from EVS. You can find them attached only on existing nodes.
    [- **ESSD2**: Extreme SSD V2 disk](tag:hws)
    [- **GPSSD2**: General Purpose SSD V2 disk](tag:hws)
  --spec.nodeTemplate.runtime.name
    optional    string    body    Container runtime:
    - Clusters of v1.25 or earlier: **docker**.
    - Clusters of v1.25 or later: Container runtime varies with the OS. For nodes running EulerOS 2.5 or EulerOS 2.8, the default container runtime is **docker**. For nodes running other OSs, the default container runtime is **containerd**.
  --spec.nodeTemplate.runtime.runtimeClass
    optional    string    body    **Definition**:
    A container runtime type.
    **Constraints**:
    A secure runtime is available only on ECS (PM) nodes in CCE Turbo clusters when containerd is the container runtime.
    **Range**:
    - **runc**: standard runtime.
    - **kata**: secure runtime. It requires C6 or C7 series ECSs (PMs) running EulerOS 2.10.
    - **kuasar-vmm**: secure runtime v2. KC2, KI2, C7 and AC8H series ECSs (PMs) running HCE 2.0 are supported. The cluster version must be v1.28.15-r70, v1.29.15-r30, v1.30.14-r30, v1.31.10-r30, v1.32.6-r30, v1.33.5-r20, or later.
    
    **Default value**:
    runc
  --spec.nodeTemplate.serverEnterpriseProjectID
    optional    string    body    **Definition** 
    Enterprise project ID of a server. CCE does not support features provided by EPS. This field is used only for synchronizing enterprise project IDs of servers. 
    **Constraints** 
    To create a node or node pool, you can specify an existing enterprise project for it. If this field is left empty, it inherits the enterprise project attributes of the cluster that runs the node or node pool. When updating a node pool, any configuration modifications you made will apply only to new nodes. You need to modify the enterprise projects of existing nodes on the EPS console. 
    **Range** 
    N/A 
    **Default Value** 
    If no value is specified during the update, this field will not be updated. If this parameter is left empty, the cluster enterprise project is returned.
  --spec.nodeTemplate.storage.storageGroups.[N].cceManaged
    optional    boolean    body    Storage space for Kubernetes and runtime components. Only one group can be set to **true**. If this parameter is left blank, the default value **false** is used.
  --spec.nodeTemplate.storage.storageGroups.[N].name
    optional    string    body    Name of a virtual storage group, which must be unique.
  --spec.nodeTemplate.storage.storageGroups.[N].selectorNames.[N]
    optional    array<string>    body    **Definition**
    Corresponds to **name** in **storageSelectors**. One group can select multiple selectors, but one selector can be selected by only one group.
    **Constraints**
    System components cannot be separately stored in the system disk and data disks. Therefore, when the selector type is set to **system**, only one selector can be selected for a group.
    **Range**
    N/A
    **Default Value**
    N/A
  --spec.nodeTemplate.storage.storageGroups.[N].virtualSpaces.[N].lvmConfig.lvType
    optional    string    body    LVM write mode. **linear** indicates the linear mode. **striped** indicates the striped mode, in which multiple disks are used to form a strip to improve disk performance.
  --spec.nodeTemplate.storage.storageGroups.[N].virtualSpaces.[N].lvmConfig.path
    optional    string    body    Path to which the disk is attached. This parameter takes effect only in user configuration. The value is an absolute path. Digits, letters, periods (.), hyphens (-), and underscores (_) are allowed.
  --spec.nodeTemplate.storage.storageGroups.[N].virtualSpaces.[N].name
    optional    string    body    Name of a virtualSpace.
    - **share**: share space configuration. **lvmConfig** needs to be configured. 
    - **Kubernetes**: Kubernetes space configuration. **lvmConfig** needs to be configured. 
    - **runtime**: runtime space configuration. **runtimeConfig** needs to be configured.
    - **user**: user space configuration. **lvmConfig** needs to be configured.
  --spec.nodeTemplate.storage.storageGroups.[N].virtualSpaces.[N].runtimeConfig.lvType
    optional    string    body    LVM write mode. **linear** indicates the linear mode. **striped** indicates the striped mode, in which multiple disks are used to form a strip to improve disk performance.
  --spec.nodeTemplate.storage.storageGroups.[N].virtualSpaces.[N].size
    optional    string    body    **Definition** 
    Size of a virtualSpace. Only integer percentages are supported, for example, 90%. 
    **Constraints** 
    - The total size of all virtualSpaces in the same storage group must be less than or equal to 100%. 
    - The size of a single virtualSpace must be greater than or equal to 1% and less than or equal to 100%. 
    **Range** 
    1% ~ 100% 
    **Default Value** 
    N/A
  --spec.nodeTemplate.storage.storageSelectors.[N].matchLabels.count
    optional    string    body    Number of disks to be selected. If this parameter is left blank, all disks of this type are selected.
  --spec.nodeTemplate.storage.storageSelectors.[N].matchLabels.iops
    optional    string    body    Disk iops for GPSSD2 or ESSD2. If this parameter is left unspecified, the disk iops is not limited. Example: 3000.
  --spec.nodeTemplate.storage.storageSelectors.[N].matchLabels.metadataCmkid
    optional    string    body    Customer master key ID of an encrypted disk. The value is a 36-byte string.
  --spec.nodeTemplate.storage.storageSelectors.[N].matchLabels.metadataEncrypted
    optional    string    body    Disk encryption identifier. **0** indicates that the disk is not encrypted, and **1** indicates that the disk is encrypted.
  --spec.nodeTemplate.storage.storageSelectors.[N].matchLabels.size
    optional    string    body    Matched disk size. If this parameter is left unspecified, the disk size is not limited. Example: 100
  --spec.nodeTemplate.storage.storageSelectors.[N].matchLabels.throughput
    optional    string    body    Disk throughput for GPSSD2. If this parameter is left unspecified, the disk throughput is not limited. Example: 125.
  --spec.nodeTemplate.storage.storageSelectors.[N].matchLabels.volumeType
    optional    string    body    **Definition** 
    EVS disk type. Supported types include **SSD**, **GPSSD**, **SAS**, **ESSD**, and **SATA**. If this parameter is left empty, there is no restriction on the EVS disk type. 
    **Constraints** 
    N/A 
    **Range** 
    N/A
    **Default Value** 
    N/A
  --spec.nodeTemplate.storage.storageSelectors.[N].name
    optional    string    body    Selector name, used as the index of **selectorNames** in **storageGroup**. Therefore, the name of each selector must be unique.
  --spec.nodeTemplate.storage.storageSelectors.[N].storageType
    optional    string    body    Specifies the storage type. Currently, only **evs** (EVS volumes) and **local** (local volumes) are supported. The local storage does not support disk selection. All local disks will form a VG. Therefore, only one storageSelector of the local type is allowed.
  --spec.nodeTemplate.taints.[N].effect
    optional    string    body    **Definition** 
    Effect of a Kubernetes taint 
    **Constraints** 
    N/A 
    **Range** 
    **NoSchedule**, **PreferNoSchedule**, and **NoExecute** 
    **Default Value** 
    N/A
  --spec.nodeTemplate.taints.[N].key
    optional    string    body    **Definition** 
    Key of a Kubernetes taint 
    **Constraints** 
    The value must contain 1 to 63 characters starting and ending with a letter or digit. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed. 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --spec.nodeTemplate.taints.[N].value
    optional    string    body    **Definition** 
    Key of a Kubernetes taint 
    **Constraints** 
    The value must contain 1 to 63 characters starting and ending with a letter or digit. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed. 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --spec.nodeTemplate.userTags.[N].key
    optional    string    body    Key of the cloud server label. The value cannot start with **CCE-** or **__type_baremetal**.
  --spec.nodeTemplate.userTags.[N].value
    optional    string    body    Value of the cloud server label.
  --spec.nodeTemplate.volumeConfig.volumeResetPolicy
    optional    string    body    **Definition** 
    Policies for retaining disk data on a node during reset.
    If this parameter is not present or left blank, **reset_managed_volumes** is used by default to clear data disks managed by CCE.
    **Constraints** 
    When a custom volume is retained, the advanced settings for mounting it to a specified directory or using it as a persistent volume cannot be modified.
    **Options** 
    - **reset_managed_volumes**: Clear data disks managed by CCE.
    - **retain_custom_volumes**: Retain custom volumes (including volumes mounted to specified directories and volumes used as local persistent volumes). The cluster version must be v1.29.15-r90, v1.30.14-r90, v1.31.14-r50, v1.32.13-r20, v1.33.12-r0, v1.34.8-r0, v1.35.5-r0, v1.36.1-r10, or later.
    
    **Default Value** 
    reset_managed_volumes
  --spec.nodeTemplate.waitPostInstallFinish
    optional    boolean    body    **Definition** 
    Whether pods can be scheduled onto a node before the post-installation script has completed execution during node creation. If this parameter is not specified or is set to **false**, pods can be scheduled to an available node after the Kubernetes node is ready. If this parameter is set to **true**, pods can be scheduled to an available node only after the Kubernetes node is ready and the post-installation script has been executed. 
    
    **Constraints** 
    N/A 
    
    **Range** 
    - **false**: Pods can be scheduled to an available node after the Kubernetes node is ready. 
    - **true**: Pods can be scheduled to an available node only after the Kubernetes node is ready and the post-installation script has been executed. 
    
    **Default Value** 
    false
  --spec.podSecurityGroups.[N].id
    optional    string    body    **Definition** 
    ID of the container security group on a node 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --spec.repairPolicy.enable
    optional    boolean    body    **Definition**
     Whether to enable the self-healing policy configured in **policy** when the system and Kubernetes component are abnormal 
     **Constraints** 
     N/A 
     **Range** 
     - **false**: Use the basic self-healing policy. 
     - **true**: Use the self-healing policy configured in **policy**. 
     
     **Default Value** 
     false
  --spec.repairPolicy.policy
    optional    string    body    **Definition** 
    Recovery policy for node self-healing 
    **Constraints** 
    - This parameter is mandatory when **enable** is set to **true**. 
    - This parameter is invalid when **enable** is set to **false**. Any value entered will not take effect, and the system uses the basic self-healing policy. 
    **Range** 
    - **restartNode**: When the system and Kubernetes components are abnormal, the node can be restarted for self-healing.
    
    **Default Value**
    N/A
  --spec.taintPolicyOnExistingNodes
    optional    string    body    **Definition**: 
    Taint synchronization policy of existing nodes. 
    **Constraints**: 
    N/A 
    **Options**: 
    - **ignore**: The taints of existing nodes in a node pool will not be updated synchronously. 
    - **refresh**: The taints of existing nodes in a node pool will be updated synchronously. 
    
    **Default value**: 
    refresh
  --spec.type
    optional    string    body    Node pool type. If this parameter is left blank, the value **vm** is used by default.
    
    - **vm**: ECS
    - **ElasticBMS**: C6 general computing-plus BMS. An example specification is **c6.22xlarge.2.physical**.
    - **pm**: Bare metal machine
  --spec.userTagsPolicyOnExistingNodes
    optional    string    body    **Definition**: 
    Resource tag synchronization policy of existing nodes. 
    **Constraints**: 
    N/A 
    **Options**: 
    - **ignore**: The resource tags of existing nodes in a node pool will not be updated synchronously. 
    - **refresh**: The resource tags of existing nodes in a node pool will be updated synchronously. 
    
    **Default value**: 
    ignore
  --status.activeNode
    optional    integer    body    **Definition**:
    Number of ready nodes in the current node pool
    **Range**:
    N/A
  --status.conditions.[N].lastProbeTime
    optional    string    body    Time when the status was last checked
  --status.conditions.[N].lastTransitTime
    optional    string    body    Time when the status was last changed
  --status.conditions.[N].message
    optional    string    body    Detailed condition description
  --status.conditions.[N].reason
    optional    string    body    Reason why the status was last changed
  --status.conditions.[N].status
    optional    string    body    **Definition**
    Current status of the condition 
    **Constraints** 
    N/A 
    **Range** 
    - **True**: The current status is met. 
    - **False**: The current status is not met. 
    
    **Default Value** 
    N/A
  --status.conditions.[N].type
    optional    string    body    **Definition** 
    Status type 
    **Constraints** 
    N/A 
    **Range** 
    - **TaintSynchronizing**: The node pool is synchronizing Kubernetes taints for its nodes. This status does not impact the scale-out behavior of the node pool. (It only applies to node pools and is not present in the scaling groups.) 
    - **LabelSynchronizing**: The node pool is synchronizing Kubernetes labels for its nodes. This status does not impact the scale-out behavior of the node pool. (It only applies to node pools and is not present in the scaling groups.) 
    - **UserTagsSynchronizing**: The node pool is synchronizing Kubernetes resource tags for its nodes. This status does not impact the scale-out behavior of the node pool. (It only applies to node pools and is not present in the scaling groups.) 
    - **ConfigurationSynchronizing**: The node pool is synchronizing settings for its nodes. This status does not impact the scale-out behavior of the node pool. (It only applies to node pools and is not present in the scaling groups.) 
    - **Scalable**: specifies whether a node pool/scaling group can be scaled out. If the status is **False**, node pool scale-out will not be triggered again. 
    - **QuotaInsufficient**: Quotas on which node pool/scaling group scale-out depends are insufficient, affecting the node pool scale-out status. 
    - **ResourceInsufficient**: Resources on which node pool/scaling group scale-out depends are insufficient, affecting the node pool scale-out status. 
    - **UnexpectedError**: The node pool/scaling group fails to be scaled out due to unexpected reasons, affecting the node pool scale-out status. 
    [- **LockedByOrder**: The scaling group is locked due to a pending order. The value of **Reason** is the ID of the order.](tag:hws,hws_hk)
    - **Error**: There is an error in the node pool/scaling group. The error is typically triggered by a deletion failure. 
    - **UnexpectedPeriodNodesIncluded**: The pay-per-use node pool contains a yearly/monthly node. This status has been deprecated. 
    
    **Default Value** 
    N/A
  --status.configurationSyncedNodeCount
    optional    integer    body    **Details**: 
    The number of nodes specified in the node pool configuration has been synchronized in the current node pool. 
    **Constraints**: 
    None 
    **Options**: 
    N/A 
    **Default value**:
    N/A
  --status.creatingNode
    optional    integer    body    Number of nodes in the creation process in the node pool
  --status.currentNode
    optional    integer    body    Total number of nodes in the current node pool (excluding the nodes that are being deleted)
  --status.deletingNode
    optional    integer    body    Number of nodes being deleted in the current node pool.
  --status.jobId
    optional    string    body    ID of a job executed on the node pool
  --status.phase
    optional    string    body    Node pool status.
    - Null: available (the number of current nodes in the node pool has reached the expected value, and no node scaling is being performed.)
    - Synchronizing: scaling in progress (the number of current nodes in the node pool does not reach the expected value and no node scaling is being performed.)
    - Synchronized: pending scaling (the number of current nodes in the node pool does not reach the expected value, or node scaling is being performed.)
    - SoldOut: The node pool cannot be scaled out. (This field is used in multiple scenarios, for example, resources in the node pool have been sold out or the resource quota is insufficient.)
    > This node pool status has been discarded and is reserved only for compatibility. You are not advised to use it. The replacements are as follows:
    > - Node pool scaling status: You can obtain accurate status of the current node pool based on parameters such as **currentNode**, **creatingNode**, or **deletingNode**.
    > - Node pool scale-out: You can use **conditions** to obtain the detailed status of a node pool. **Scalable** can replace **SoldOut**.
    - **Deleting**: The object is being deleted.
    - **Error**: An error occurs.
  --status.repairFailedNode
    optional    integer    body    **Definition** 
    Number of nodes that failed to be repaired in the current node pool 
    **Constraints**
    N/A 
    **Range**
    N/A
    **Default Value**
    N/A
  --status.repairingNode
    optional    integer    body    **Definition** 
    Number of nodes being repaired in the current node pool 
    **Constraints**
    N/A 
    **Range**
    N/A
    **Default Value**
    N/A
  --status.scaleGroupStatuses.[N].activeNodeCount
    optional    integer    body    **Definition**:
    Number of ready nodes in the scaling group
    **Range**:
    N/A
  --status.scaleGroupStatuses.[N].conditions.[N].lastProbeTime
    optional    string    body    Time when the status was last checked
  --status.scaleGroupStatuses.[N].conditions.[N].lastTransitTime
    optional    string    body    Time when the status was last changed
  --status.scaleGroupStatuses.[N].conditions.[N].message
    optional    string    body    Detailed condition description
  --status.scaleGroupStatuses.[N].conditions.[N].reason
    optional    string    body    Reason why the status was last changed
  --status.scaleGroupStatuses.[N].conditions.[N].status
    optional    string    body    **Definition**
    Current status of the condition 
    **Constraints** 
    N/A 
    **Range** 
    - **True**: The current status is met. 
    - **False**: The current status is not met. 
    
    **Default Value** 
    N/A
  --status.scaleGroupStatuses.[N].conditions.[N].type
    optional    string    body    **Definition** 
    Status type 
    **Constraints** 
    N/A 
    **Range** 
    - **TaintSynchronizing**: The node pool is synchronizing Kubernetes taints for its nodes. This status does not impact the scale-out behavior of the node pool. (It only applies to node pools and is not present in the scaling groups.) 
    - **LabelSynchronizing**: The node pool is synchronizing Kubernetes labels for its nodes. This status does not impact the scale-out behavior of the node pool. (It only applies to node pools and is not present in the scaling groups.) 
    - **UserTagsSynchronizing**: The node pool is synchronizing Kubernetes resource tags for its nodes. This status does not impact the scale-out behavior of the node pool. (It only applies to node pools and is not present in the scaling groups.) 
    - **ConfigurationSynchronizing**: The node pool is synchronizing settings for its nodes. This status does not impact the scale-out behavior of the node pool. (It only applies to node pools and is not present in the scaling groups.) 
    - **Scalable**: specifies whether a node pool/scaling group can be scaled out. If the status is **False**, node pool scale-out will not be triggered again. 
    - **QuotaInsufficient**: Quotas on which node pool/scaling group scale-out depends are insufficient, affecting the node pool scale-out status. 
    - **ResourceInsufficient**: Resources on which node pool/scaling group scale-out depends are insufficient, affecting the node pool scale-out status. 
    - **UnexpectedError**: The node pool/scaling group fails to be scaled out due to unexpected reasons, affecting the node pool scale-out status. 
    [- **LockedByOrder**: The scaling group is locked due to a pending order. The value of **Reason** is the ID of the order.](tag:hws,hws_hk)
    - **Error**: There is an error in the node pool/scaling group. The error is typically triggered by a deletion failure. 
    - **UnexpectedPeriodNodesIncluded**: The pay-per-use node pool contains a yearly/monthly node. This status has been deprecated. 
    
    **Default Value** 
    N/A
  --status.scaleGroupStatuses.[N].creationTimestamp
    optional    string    body    The time when the scaling group was created.
  --status.scaleGroupStatuses.[N].desiredNodeCount
    optional    integer    body    Expected number of nodes.
  --status.scaleGroupStatuses.[N].existingNodeCount.postPaid
    optional    integer    body    Number of pay-per-use nodes.
  --status.scaleGroupStatuses.[N].existingNodeCount.prePaid
    optional    integer    body    Number of yearly/monthly nodes.
  --status.scaleGroupStatuses.[N].existingNodeCount.total
    optional    integer    body    Total number of pay-per-use and yearly/monthly nodes.
  --status.scaleGroupStatuses.[N].name
    optional    string    body    Name of the scaling group.
  --status.scaleGroupStatuses.[N].phase
    optional    string    body    Scaling group status.
    - Null: available (the number of current nodes in the scaling group has reached the expected value, and no node scaling is being performed.)
    - Synchronizing: scaling in progress (the number of current nodes in the scaling group does not reach the expected value and no node scaling is being performed.)
    - Synchronized: pending scaling (the number of current nodes in the scaling group does not reach the expected value, or node scaling is being performed.)
    - SoldOut: The scaling group cannot be scaled out. (This field is used in multiple scenarios, for example, resources in the scaling group have been sold out or the resource quota is insufficient.)
    > This scaling group status has been discarded and is reserved only for compatibility. You are not advised to use it. The replacements are as follows:
    > - Scaling group scaling status: You can obtain accurate status of the current node pool based on parameters such as **desiredNodeCount**, **existingNodeCount**, or **upcomingNodeCount**.
    > - Scaling group scale-out: You can use **conditions** to obtain the detailed status of a scaling group. **Scalable** can replace **SoldOut**.
    - **Deleting**: The object is being deleted.
    - **Error**: An error occurs.
  --status.scaleGroupStatuses.[N].scaleDownDisabledNodeCount
    optional    integer    body    Number of nodes that cannot be scaled in.
  --status.scaleGroupStatuses.[N].uid
    optional    string    body    UUID of the scaling group.
  --status.scaleGroupStatuses.[N].unpaidScaleNodeCount
    optional    integer    body    Number of nodes to be paid.
  --status.scaleGroupStatuses.[N].upcomingNodeCount.postPaid
    optional    integer    body    Number of pay-per-use nodes.
  --status.scaleGroupStatuses.[N].upcomingNodeCount.prePaid
    optional    integer    body    Number of yearly/monthly nodes.
  --status.scaleGroupStatuses.[N].upcomingNodeCount.total
    optional    integer    body    Total number of pay-per-use and yearly/monthly nodes.
  --status.scaleGroupStatuses.[N].updateTimestamp
    optional    string    body    The time when the scaling group was last updated.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCE CreateNodePool/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCE CreateNodePool/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "apiVersion": "string",
    "kind": "string",
    "metadata": {
      "annotations": {
        "{*}": "value"
      },
      "creationTimestamp": "string",
      "name": "string",
      "resourceVersion": 0,
      "uid": "string",
      "updateTimestamp": "string"
    },
    "spec": {
      "autoscaling": {
        "enable": true,
        "maxNodeCount": 0,
        "minNodeCount": 0,
        "priority": 0,
        "scaleDownCooldownTime": 0,
        "scaleDownUnneededTime": 0,
        "scaleDownUtilizationThreshold": 0
      },
      "customSecurityGroups": [
        {}
      ],
      "extensionScaleGroups": [
        {
          "metadata": {
            "name": "string",
            "uid": "string"
          },
          "spec": {
            "autoscaling": {
              "enable": true,
              "extensionPriority": 0,
              "maxNodeCount": 0,
              "minNodeCount": 0
            },
            "az": "string",
            "capacityReservationSpecification": {
              "id": "string",
              "preference": "string"
            },
            "flavor": "string"
          }
        }
      ],
      "initialNodeCount": 0,
      "labelPolicyOnExistingNodes": "string",
      "nodeManagement": {
        "serverGroupReference": "string"
      },
      "nodeTemplate": {
        "az": "string",
        "billingMode": 0,
        "configurationsOverride": [
          {
            "configurations": [
              {
                "name": "string",
                "value": {}
              }
            ],
            "name": "string"
          }
        ],
        "count": 0,
        "dataVolumes": [
          {
            "cluster_id": "string",
            "cluster_type": "string",
            "extendParam": {
              "{*}": "value"
            },
            "hw:passthrough": true,
            "iops": 0,
            "metadata": {
              "__system__cmkid": "string",
              "__system__encrypted": "string"
            },
            "size": 0,
            "throughput": 0,
            "volumetype": "string"
          }
        ],
        "dedicatedHostId": "string",
        "ecsGroupId": "string",
        "extendParam": {
          "DockerLVMConfigOverride": "string",
          "agency_name": "string",
          "alpha": {
            "cce/NodeImageID": "string",
            "cce/postInstall": "string",
            "cce/preInstall": "string"
          },
          "chargingMode": 0,
          "containerBaseSize": 0,
          "dockerBaseSize": 0,
          "ecs:performancetype": "string",
          "init-node-password": "******",
          "isAutoPay": "string",
          "isAutoRenew": "string",
          "kubeReservedMem": 0,
          "marketType": "spot",
          "maxPods": 0,
          "nicMultiqueue": "string",
          "nicThreshold": "string",
          "offloadNode": "string",
          "orderID": "string",
          "periodNum": 0,
          "periodType": "string",
          "productID": "string",
          "publicKey": "string",
          "securityReinforcementType": "null",
          "serverMetadataHttpTokens": "string",
          "spotPrice": "0.25",
          "systemReservedMem": 0
        },
        "faultDomain": "FD1",
        "flavor": "string",
        "hostnameConfig": {
          "type": "privateIp"
        },
        "initializedConditions": [
          {}
        ],
        "isStatic": true,
        "k8sTags": {
          "{*}": "value"
        },
        "login": {
          "removeSSHKey": true,
          "removeUserPassword": true,
          "sshKey": "string",
          "userPassword": {
            "password": "string",
            "username": "string"
          }
        },
        "nodeNameTemplate": {
          "nodeNamePrefix": "prefix",
          "nodeNameSuffix": "suffix"
        },
        "nodeNicSpec": {
          "extNics": [
            {
              "fixedIps": [
                {}
              ],
              "ipBlock": "string",
              "subnetId": "string",
              "subnetList": [
                {}
              ]
            }
          ],
          "primaryNic": {
            "fixedIps": [
              {}
            ],
            "ipBlock": "string",
            "subnetId": "string",
            "subnetList": [
              {}
            ]
          }
        },
        "offloadNode": true,
        "os": "string",
        "partition": "string",
        "publicIP": {
          "bandwidth": {
            "chargemode": "string",
            "sharetype": "string",
            "size": 0
          },
          "iptype": "string"
        },
        "rootVolume": {
          "cluster_id": "string",
          "cluster_type": "string",
          "extendParam": {
            "{*}": "value"
          },
          "hw:passthrough": true,
          "iops": 0,
          "metadata": {
            "__system__cmkid": "string",
            "__system__encrypted": "string"
          },
          "size": 0,
          "throughput": 0,
          "volumetype": "string"
        },
        "runtime": {
          "name": "docker",
          "runtimeClass": "runc"
        },
        "serverEnterpriseProjectID": "string",
        "storage": {
          "storageGroups": [
            {
              "cceManaged": true,
              "name": "string",
              "selectorNames": [
                {}
              ],
              "virtualSpaces": [
                {
                  "lvmConfig": {
                    "lvType": "string",
                    "path": "string"
                  },
                  "name": "string",
                  "runtimeConfig": {
                    "lvType": "string"
                  },
                  "size": "string"
                }
              ]
            }
          ],
          "storageSelectors": [
            {
              "matchLabels": {
                "count": "string",
                "iops": "string",
                "metadataCmkid": "string",
                "metadataEncrypted": "string",
                "size": "string",
                "throughput": "string",
                "volumeType": "string"
              },
              "name": "string",
              "storageType": "string"
            }
          ]
        },
        "taints": [
          {
            "effect": "NoSchedule",
            "key": "string",
            "value": "string"
          }
        ],
        "userTags": [
          {
            "key": "string",
            "value": "string"
          }
        ],
        "volumeConfig": {
          "volumeResetPolicy": "reset_managed_volumes"
        },
        "waitPostInstallFinish": true
      },
      "podSecurityGroups": [
        {
          "id": "string"
        }
      ],
      "repairPolicy": {
        "enable": true,
        "policy": "string"
      },
      "taintPolicyOnExistingNodes": "string",
      "type": "vm",
      "userTagsPolicyOnExistingNodes": "string"
    },
    "status": {
      "activeNode": 0,
      "conditions": [
        {
          "lastProbeTime": "string",
          "lastTransitTime": "string",
          "message": "string",
          "reason": "string",
          "status": "string",
          "type": "TaintSynchronizing"
        }
      ],
      "configurationSyncedNodeCount": 0,
      "creatingNode": 0,
      "currentNode": 0,
      "deletingNode": 0,
      "jobId": "string",
      "phase": "Synchronizing",
      "repairFailedNode": 0,
      "repairingNode": 0,
      "scaleGroupStatuses": [
        {
          "activeNodeCount": 0,
          "conditions": [
            {
              "lastProbeTime": "string",
              "lastTransitTime": "string",
              "message": "string",
              "reason": "string",
              "status": "string",
              "type": "TaintSynchronizing"
            }
          ],
          "creationTimestamp": "string",
          "desiredNodeCount": 0,
          "existingNodeCount": {
            "postPaid": 0,
            "prePaid": 0,
            "total": 0
          },
          "name": "string",
          "phase": "Synchronizing",
          "scaleDownDisabledNodeCount": 0,
          "uid": "string",
          "unpaidScaleNodeCount": 0,
          "upcomingNodeCount": {
            "postPaid": 0,
            "prePaid": 0,
            "total": 0
          },
          "updateTimestamp": "string"
        }
      ]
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
hcloud CCE CreateNodePool/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  kind
    string    API type. The value is fixed at **NodePool**.
  apiVersion
    string    API version. The value is fixed at **v3**.
  metadata.name
    string    Node pool name.
    
    > Naming rules:
    >
    > Enter 1 to 50 characters, starting with a lowercase letter and not ending with a hyphen (-). Only lowercase letters, digits, and hyphens (-) are allowed.
    >
    >  - You cannot create node pools named DefaultPool.
  metadata.uid
    string    UID of the node pool. The value is automatically generated after the object is updated. A user-defined value will not take effect.
  metadata.annotations.{*}
    string    Annotations of a node pool in key-value pairs
  metadata.updateTimestamp
    string    Update time.
  metadata.creationTimestamp
    string    Creation time.
  metadata.resourceVersion
    integer    **Definition** 
    Timestamp of the last update time of a node pool 
    **Constraints** 
    The value is automatically recorded when a node pool is created and cannot be specified. 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  spec.type
    string    Node pool type. If this parameter is left blank, the value **vm** is used by default.
    
    - **vm**: ECS
    - **ElasticBMS**: C6 general computing-plus BMS. An example specification is **c6.22xlarge.2.physical**.
    - **pm**: Bare metal machine
  spec.nodeTemplate.flavor
    string    **Definition** 
    Node flavors. For details about the node flavors supported by CCE clusters, see [Node Specifications](cce_02_0368.xml). 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  spec.nodeTemplate.az
    string    **Definition** 
    AZ where the node to be created is located. You need to specify the AZ name. Random AZs will not be allocated to the nodes created using APIs. 
    [For details about AZs supported by CCE, see [Regions and Endpoints](https://console.huaweicloud.com/en-us/apiexplorer/#/endpoint/CCE).](tag:hws) 
    [For details about AZs supported by CCE, see [Regions and Endpoints](https://console-intl.huaweicloud.com/apiexplorer/#/endpoint/CCE).](tag:hws_hk) 
    **Constraints** 
    When you are creating a node pool and configuring a scaling group, this parameter cannot be set to **random**. 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  spec.nodeTemplate.os
    string    **Definition** 
    OS type of a node. For details about the supported OSs, see [Node OSs](node-os.xml). 
    **Constraints** 
    - If this parameter is not specified when you create a node, CCE automatically selects an OS version supported by the cluster version. 
    - If the selected OS is not supported by the current cluster version, it will be automatically replaced with a supported OS of the same series. 
    - If the **alpha.cce/NodeImageID** parameter in **extendParam** is specified during node creation, the node will use private images. In this case, this parameter is optional. 
    [- If the **securityReinforcementType** parameter in **extendParam** is set to **cybersecurity** during node creation, security hardening will be enabled for the node. In this case, the node OS must be Huawei Cloud EulerOS 2.0. If no private image is configured, this parameter must be set to **Huawei Cloud EulerOS 2.0**. If a private image is configured and the private image uses Huawei Cloud EulerOS 2.0, this parameter is optional.](tag:hws) 
    
    **Range** 
    N/A 
    **Default Value** 
    N/A
  spec.nodeTemplate.login.sshKey
    string    **Details**:
    Name of the key pair used for login
    **Constraints**:
    None
    **Options**:
    N/A
    **Default value**:
    N/A
  spec.nodeTemplate.login.userPassword.username
    string    Login account. Defaults to **root**.
  spec.nodeTemplate.login.userPassword.password
    string    If a username and a password are used to create a node, this field is shielded in the response body.
    A password must meet the following complexity requirements:
    - Contains 8 to 26 characters.
    - Contains at least three of the following character types: uppercase letters, lowercase letters, digits, and special characters (!@$%^-_=+[{}]:,./?~#*)
    - Cannot contain the username or the username spelled backwards.
    The **password** field must be salted during node creation. For details, see [Adding a Salt in the password Field When Creating a Node](add-salt.xml).
  spec.nodeTemplate.login.removeUserPassword
    boolean    **Definition** 
    Whether to remove the password login setting of a node pool during the node pool update 
    **Constraints** 
    This parameter is supported only during node pool updates. If it is set to **true**, no user password can be specified. 
    **Range** 
    N/A 
    **Default Value** 
    false
  spec.nodeTemplate.login.removeSSHKey
    boolean    **Definition** 
    Whether to remove the key pair login setting of a node pool during the node pool update 
    **Constraints** 
    This parameter is supported only during node pool updates. If it is set to **true**, no SSH key can be specified. 
    **Range** 
    N/A 
    **Default Value** 
    false
  spec.nodeTemplate.volumeConfig.volumeResetPolicy
    string    **Definition** 
    Policies for retaining disk data on a node during reset.
    If this parameter is not present or left blank, **reset_managed_volumes** is used by default to clear data disks managed by CCE.
    **Constraints** 
    When a custom volume is retained, the advanced settings for mounting it to a specified directory or using it as a persistent volume cannot be modified.
    **Options** 
    - **reset_managed_volumes**: Clear data disks managed by CCE.
    - **retain_custom_volumes**: Retain custom volumes (including volumes mounted to specified directories and volumes used as local persistent volumes). The cluster version must be v1.29.15-r90, v1.30.14-r90, v1.31.14-r50, v1.32.13-r20, v1.33.12-r0, v1.34.8-r0, v1.35.5-r0, v1.36.1-r10, or later.
    
    **Default Value** 
    reset_managed_volumes
  spec.nodeTemplate.rootVolume.size
    integer    **Definition** Disk size, in GiB 
    **Constraints** N/A 
    **Range** 
    - System disk: 40 to 1024 
    [- Value range for data disks: 100 to 32768](tag:sbc,hk_sbc,ctc,cmcc,g42,tm,hk_tm,hk_g42,hcso) 
    [- Value range for the first data disk: 20 to 32768 (When **storage** is not specified, this value range becomes 100 to 32768.)](tag:hws,hws_hk) 
    [- Value range for the first data disk: 100 to 32768](tag:hcs) 
    [- Value range for other data disks: 10 to 32768 (When **storage** is not specified, this value range becomes 100 to 32768.)](tag:hws,hws_hk,hcs) 
    [> For clusters of v1.28 and later, the value range of the system disk size can be 20 to 1024.](tag:hws,hws_hk) 
    
    **Default Value** N/A
  spec.nodeTemplate.rootVolume.volumetype
    string    Disk type. For details about possible values, see the description of the **root_volume** parameter in the API used to create an ECS in the ECS API reference.
    
    - **SAS**: high I/O disk
    - **SSD**: ultra-high I/O disk
    - **SATA**: common I/O disk SATA disks have been removed from EVS. You can find them attached only on existing nodes.
    [- **ESSD2**: Extreme SSD V2 disk](tag:hws)
    [- **GPSSD2**: General Purpose SSD V2 disk](tag:hws)
  spec.nodeTemplate.rootVolume.iops
    integer    When the disk type is GPSSD2 or ESSD2, parameter iops must be configured.
    > - Pay-per-use
    > - For details, see [Disk Types and Performance](https://support.huaweicloud.com/intl/en-us/productdesc-evs/en-us_topic_0014580744.html).
  spec.nodeTemplate.rootVolume.throughput
    integer    When the disk type is GPSSD2, parameter throughput must be configured.
    > - Pay-per-use
    > - For details, see [Disk Types and Performance](https://support.huaweicloud.com/intl/en-us/productdesc-evs/en-us_topic_0014580744.html).
  spec.nodeTemplate.rootVolume.extendParam.{*}
    object    **Definition**
    Extended disk parameters, defined in **extendparam** in the API used to create an ECS.
    [For details, see [extendparam Field Description for Creating Disks](https://support.huaweicloud.com/en-us/api-ecs/en-us_topic_0167957246.html#section8).](tag:hws)
    [For details, see [extendparam Field Description for Creating Disks](https://support.huaweicloud.com/intl/en-us/api-ecs/en-us_topic_0167957246.html#section8).](tag:hws_hk)
    
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  spec.nodeTemplate.rootVolume.cluster_id
    string    ID of the storage pool used by the ECS system disk. This field is used only for DeC clusters, which functions as **dssPoolID**, that is, the ID of the DSS storage pool.
    
    [To obtain the value, see the **ID** field in the [API used to obtain details of a DSS storage pool](https://support.huaweicloud.com/en-us/api-dss/dss_02_1001.html).](tag:hws)
    [To obtain the value, see the **ID** field in the [API used to obtain details of a DSS storage pool](https://support.huaweicloud.com/intl/en-us/api-dss/dss_02_1001.html).](tag:hws_hk)
  spec.nodeTemplate.rootVolume.cluster_type
    string    Storage class of the cloud server system disk. The value is always **dss**. This field is used only for DeC clusters.
  spec.nodeTemplate.rootVolume.hw:passthrough
    boolean    - Pay attention to this field if your ECS is SDI-compliant. If the value of this field is **true**, an SCSI disk will be created.
    - If the node pool type is **ElasticBMS**, this field must be set to **true**.
    - If a node specification involves local disks and EVS disks at the same time, set the disk initialization parameters. For details, see [Attaching Disks to a Node](node_storage_example.xml).
  spec.nodeTemplate.rootVolume.metadata.__system__encrypted
    string    Whether the EVS disk is encrypted. The value **0** indicates that the EVS disk is not encrypted, and the value **1** indicates that the EVS disk is encrypted.
    
    If this parameter is not specified, EVS disks will not be encrypted by default.
  spec.nodeTemplate.rootVolume.metadata.__system__cmkid
    string    CMK ID, which indicates encryption in **metadata**. This field is used with **__system__encrypted**.
  spec.nodeTemplate.dataVolumes.[N].size
    integer    **Definition** Disk size, in GiB 
    **Constraints** N/A 
    **Range** 
    - System disk: 40 to 1024 
    [- Value range for data disks: 100 to 32768](tag:sbc,hk_sbc,ctc,cmcc,g42,tm,hk_tm,hk_g42,hcso) 
    [- Value range for the first data disk: 20 to 32768 (When **storage** is not specified, this value range becomes 100 to 32768.)](tag:hws,hws_hk) 
    [- Value range for the first data disk: 100 to 32768](tag:hcs) 
    [- Value range for other data disks: 10 to 32768 (When **storage** is not specified, this value range becomes 100 to 32768.)](tag:hws,hws_hk,hcs) 
    [> For clusters of v1.28 and later, the value range of the system disk size can be 20 to 1024.](tag:hws,hws_hk) 
    
    **Default Value** N/A
  spec.nodeTemplate.dataVolumes.[N].volumetype
    string    Disk type. For details about possible values, see the description of the **root_volume** parameter in the API used to create an ECS in the ECS API reference.
    
    - **SAS**: high I/O disk
    - **SSD**: ultra-high I/O disk
    - **SATA**: common I/O disk SATA disks have been removed from EVS. You can find them attached only on existing nodes.
    [- **ESSD2**: Extreme SSD V2 disk](tag:hws)
    [- **GPSSD2**: General Purpose SSD V2 disk](tag:hws)
  spec.nodeTemplate.dataVolumes.[N].iops
    integer    When the disk type is GPSSD2 or ESSD2, parameter iops must be configured.
    > - Pay-per-use
    > - For details, see [Disk Types and Performance](https://support.huaweicloud.com/intl/en-us/productdesc-evs/en-us_topic_0014580744.html).
  spec.nodeTemplate.dataVolumes.[N].throughput
    integer    When the disk type is GPSSD2, parameter throughput must be configured.
    > - Pay-per-use
    > - For details, see [Disk Types and Performance](https://support.huaweicloud.com/intl/en-us/productdesc-evs/en-us_topic_0014580744.html).
  spec.nodeTemplate.dataVolumes.[N].extendParam.{*}
    object    **Definition**
    Extended disk parameters, defined in **extendparam** in the API used to create an ECS.
    [For details, see [extendparam Field Description for Creating Disks](https://support.huaweicloud.com/en-us/api-ecs/en-us_topic_0167957246.html#section8).](tag:hws)
    [For details, see [extendparam Field Description for Creating Disks](https://support.huaweicloud.com/intl/en-us/api-ecs/en-us_topic_0167957246.html#section8).](tag:hws_hk)
    
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  spec.nodeTemplate.dataVolumes.[N].cluster_id
    string    ID of the storage pool used by the ECS system disk. This field is used only for DeC clusters, which functions as **dssPoolID**, that is, the ID of the DSS storage pool.
    
    [To obtain the value, see the **ID** field in the [API used to obtain details of a DSS storage pool](https://support.huaweicloud.com/en-us/api-dss/dss_02_1001.html).](tag:hws)
    [To obtain the value, see the **ID** field in the [API used to obtain details of a DSS storage pool](https://support.huaweicloud.com/intl/en-us/api-dss/dss_02_1001.html).](tag:hws_hk)
  spec.nodeTemplate.dataVolumes.[N].cluster_type
    string    Storage class of the cloud server system disk. The value is always **dss**. This field is used only for DeC clusters.
  spec.nodeTemplate.dataVolumes.[N].hw:passthrough
    boolean    - Pay attention to this field if your ECS is SDI-compliant. If the value of this field is **true**, an SCSI disk will be created.
    - If the node pool type is **ElasticBMS**, this field must be set to **true**.
    - If a node specification involves local disks and EVS disks at the same time, set the disk initialization parameters. For details, see [Attaching Disks to a Node](node_storage_example.xml).
  spec.nodeTemplate.dataVolumes.[N].metadata.__system__encrypted
    string    Whether the EVS disk is encrypted. The value **0** indicates that the EVS disk is not encrypted, and the value **1** indicates that the EVS disk is encrypted.
    
    If this parameter is not specified, EVS disks will not be encrypted by default.
  spec.nodeTemplate.dataVolumes.[N].metadata.__system__cmkid
    string    CMK ID, which indicates encryption in **metadata**. This field is used with **__system__encrypted**.
  spec.nodeTemplate.storage.storageSelectors.[N].name
    string    Selector name, used as the index of **selectorNames** in **storageGroup**. Therefore, the name of each selector must be unique.
  spec.nodeTemplate.storage.storageSelectors.[N].storageType
    string    Specifies the storage type. Currently, only **evs** (EVS volumes) and **local** (local volumes) are supported. The local storage does not support disk selection. All local disks will form a VG. Therefore, only one storageSelector of the local type is allowed.
  spec.nodeTemplate.storage.storageSelectors.[N].matchLabels.size
    string    Matched disk size. If this parameter is left unspecified, the disk size is not limited. Example: 100
  spec.nodeTemplate.storage.storageSelectors.[N].matchLabels.volumeType
    string    **Definition** 
    EVS disk type. Supported types include **SSD**, **GPSSD**, **SAS**, **ESSD**, and **SATA**. If this parameter is left empty, there is no restriction on the EVS disk type. 
    **Constraints** 
    N/A 
    **Range** 
    N/A
    **Default Value** 
    N/A
  spec.nodeTemplate.storage.storageSelectors.[N].matchLabels.iops
    string    Disk iops for GPSSD2 or ESSD2. If this parameter is left unspecified, the disk iops is not limited. Example: 3000.
  spec.nodeTemplate.storage.storageSelectors.[N].matchLabels.throughput
    string    Disk throughput for GPSSD2. If this parameter is left unspecified, the disk throughput is not limited. Example: 125.
  spec.nodeTemplate.storage.storageSelectors.[N].matchLabels.metadataEncrypted
    string    Disk encryption identifier. **0** indicates that the disk is not encrypted, and **1** indicates that the disk is encrypted.
  spec.nodeTemplate.storage.storageSelectors.[N].matchLabels.metadataCmkid
    string    Customer master key ID of an encrypted disk. The value is a 36-byte string.
  spec.nodeTemplate.storage.storageSelectors.[N].matchLabels.count
    string    Number of disks to be selected. If this parameter is left blank, all disks of this type are selected.
  spec.nodeTemplate.storage.storageGroups.[N].name
    string    Name of a virtual storage group, which must be unique.
  spec.nodeTemplate.storage.storageGroups.[N].cceManaged
    boolean    Storage space for Kubernetes and runtime components. Only one group can be set to **true**. If this parameter is left blank, the default value **false** is used.
  spec.nodeTemplate.storage.storageGroups.[N].selectorNames.[N]
    array<string>    **Definition**
    Corresponds to **name** in **storageSelectors**. One group can select multiple selectors, but one selector can be selected by only one group.
    **Constraints**
    System components cannot be separately stored in the system disk and data disks. Therefore, when the selector type is set to **system**, only one selector can be selected for a group.
    **Range**
    N/A
    **Default Value**
    N/A
  spec.nodeTemplate.storage.storageGroups.[N].virtualSpaces.[N].name
    string    Name of a virtualSpace.
    - **share**: share space configuration. **lvmConfig** needs to be configured. 
    - **Kubernetes**: Kubernetes space configuration. **lvmConfig** needs to be configured. 
    - **runtime**: runtime space configuration. **runtimeConfig** needs to be configured.
    - **user**: user space configuration. **lvmConfig** needs to be configured.
  spec.nodeTemplate.storage.storageGroups.[N].virtualSpaces.[N].size
    string    **Definition** 
    Size of a virtualSpace. Only integer percentages are supported, for example, 90%. 
    **Constraints** 
    - The total size of all virtualSpaces in the same storage group must be less than or equal to 100%. 
    - The size of a single virtualSpace must be greater than or equal to 1% and less than or equal to 100%. 
    **Range** 
    1% ~ 100% 
    **Default Value** 
    N/A
  spec.nodeTemplate.storage.storageGroups.[N].virtualSpaces.[N].lvmConfig.lvType
    string    LVM write mode. **linear** indicates the linear mode. **striped** indicates the striped mode, in which multiple disks are used to form a strip to improve disk performance.
  spec.nodeTemplate.storage.storageGroups.[N].virtualSpaces.[N].lvmConfig.path
    string    Path to which the disk is attached. This parameter takes effect only in user configuration. The value is an absolute path. Digits, letters, periods (.), hyphens (-), and underscores (_) are allowed.
  spec.nodeTemplate.storage.storageGroups.[N].virtualSpaces.[N].runtimeConfig.lvType
    string    LVM write mode. **linear** indicates the linear mode. **striped** indicates the striped mode, in which multiple disks are used to form a strip to improve disk performance.
  spec.nodeTemplate.publicIP.iptype
    string    **Details**: 
    EIP type, specified in **publicip.type** in the API for assigning an EIP. 
    [For details, see [Assigning an EIP](https://support.huaweicloud.com/en-us/api-eip/eip_api_0001.html).](tag:hws) 
    [For details, see [Assigning an EIP](https://support.huaweicloud.com/intl/en-us/api-eip/eip_api_0001.html).](tag:hws_hk) 
    **Constraints**: 
    None 
    **Options**: 
    N/A 
    **Default value**: 
    N/A
  spec.nodeTemplate.publicIP.bandwidth.chargemode
    string    **Details**: 
    Bandwidth billing mode 
    > - Billed by bandwidth: The billing will be based on the data transmission rate (in Mbps) of public networks. This billing mode is recommended if your bandwidth usage is higher than 10%. 
    > - Billed by traffic: The billing is based on the total amount of data (in GB) transmitted over the public network. This mode is available only when you are creating a pay-per-use node. This billing mode is recommended if your bandwidth usage is lower than 10%. 
    
    **Constraints**: 
    None 
    **Options**: 
    - If this field is not specified, the billing is based on bandwidth. 
    - If the field value is empty, the billing is based on bandwidth. 
    - If the field is set to **bandwidth**, the billing is based on bandwidth
    - If the field value is **traffic**, the billing is based on traffic. 
    - If the value is out of the preceding options, the cloud server will fail to be created. 
    
    **Default value**: 
    N/A
  spec.nodeTemplate.publicIP.bandwidth.size
    integer    **Details**: 
    Bandwidth size, specified in **bandwidth.size** in the API for assigning an EIP. 
    [For details, see [Assigning an EIP](https://support.huaweicloud.com/en-us/api-eip/eip_api_0001.html).](tag:hws) 
    [For details, see [Assigning an EIP](https://support.huaweicloud.com/intl/en-us/api-eip/eip_api_0001.html).](tag:hws_hk) 
    **Constraints**: 
    None 
    **Options**: 
    N/A 
    **Default value**:
    N/A
  spec.nodeTemplate.publicIP.bandwidth.sharetype
    string    **Details**: 
    Bandwidth sharing type. Dedicated bandwidth is supported only. **PER** specifies dedicated bandwidth. 
    **Constraints**: 
    None 
    **Options**:
    N/A 
    **Default value**: 
    N/A
  spec.nodeTemplate.nodeNicSpec.primaryNic.subnetId
    string    ID of the subnet to which the NIC belongs. If **subnetId** is not specified when creating the primary NIC, the cluster subnet is used. When creating a secondary NIC, you must specify **subnetId**.
  spec.nodeTemplate.nodeNicSpec.primaryNic.fixedIps.[N]
    array<string>    **Definition** 
    The IP address of a primary network interface is specified using **fixedIps**. The number of IP addresses cannot be greater than the number of created nodes. 
    **Constraints** 
    - Either **fixedIps** or **ipBlock** can be specified. 
    - **fixedIps** cannot be specified for extended network interfaces. 
    - This parameter cannot be configured during node pool creation. 
    - This parameter is not present in the responses related to node pools.
  spec.nodeTemplate.nodeNicSpec.primaryNic.ipBlock
    string    **Definition** 
    CIDR format of the IP address range of the primary network interface. The IP address of a created node falls in this range. 
    **Constraints** 
    - Either **fixedIps** or **ipBlock** can be specified. 
    - This parameter cannot be configured during node pool creation. 
    - This parameter is not present in the responses related to node pools. 
    
    **Range** 
    N/A 
    **Default Value** 
    N/A
  spec.nodeTemplate.nodeNicSpec.primaryNic.subnetList.[N]
    array<string>    **Definition**: 
    Network ID list of the subnet where the network interface resides. Multiple subnets can be configured for a node pool. 
    **Constraints**: 
    A maximum of 20 subnets can be configured
  spec.nodeTemplate.nodeNicSpec.extNics.[N].subnetId
    string    ID of the subnet to which the NIC belongs. If **subnetId** is not specified when creating the primary NIC, the cluster subnet is used. When creating a secondary NIC, you must specify **subnetId**.
  spec.nodeTemplate.nodeNicSpec.extNics.[N].fixedIps.[N]
    array<string>    **Definition** 
    The IP address of a primary network interface is specified using **fixedIps**. The number of IP addresses cannot be greater than the number of created nodes. 
    **Constraints** 
    - Either **fixedIps** or **ipBlock** can be specified. 
    - **fixedIps** cannot be specified for extended network interfaces. 
    - This parameter cannot be configured during node pool creation. 
    - This parameter is not present in the responses related to node pools.
  spec.nodeTemplate.nodeNicSpec.extNics.[N].ipBlock
    string    **Definition** 
    CIDR format of the IP address range of the primary network interface. The IP address of a created node falls in this range. 
    **Constraints** 
    - Either **fixedIps** or **ipBlock** can be specified. 
    - This parameter cannot be configured during node pool creation. 
    - This parameter is not present in the responses related to node pools. 
    
    **Range** 
    N/A 
    **Default Value** 
    N/A
  spec.nodeTemplate.nodeNicSpec.extNics.[N].subnetList.[N]
    array<string>    **Definition**: 
    Network ID list of the subnet where the network interface resides. Multiple subnets can be configured for a node pool. 
    **Constraints**: 
    A maximum of 20 subnets can be configured
  spec.nodeTemplate.count
    integer    **Definition** 
    Number of nodes that can be created at a time 
    **Constraints** 
    - This parameter can be left empty when it is used for a node pool. 
    - This parameter is not returned during node pool creation or updates. 
    - This parameter is mandatory during node creation. 
    
    **Range** 
    Positive integers that are greater than or equal to 1 and less than or equal to the maximum limit 
    **Default Value** 
    N/A
  spec.nodeTemplate.billingMode
    integer    **Definition** 
    Billing mode of a node 
    **Constraints** 
    N/A 
    **Range** 
    - **0**: pay-per-use 
    [- **1**: yearly/monthly](tag:hws,hws_hk) 
    [- **2**: (Deprecated) yearly/monthly billing with auto payment enabled](tag:hws,hws_hk) 
    
    **Default Value** 
    0
  spec.nodeTemplate.taints.[N].key
    string    **Definition** 
    Key of a Kubernetes taint 
    **Constraints** 
    The value must contain 1 to 63 characters starting and ending with a letter or digit. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed. 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  spec.nodeTemplate.taints.[N].value
    string    **Definition** 
    Key of a Kubernetes taint 
    **Constraints** 
    The value must contain 1 to 63 characters starting and ending with a letter or digit. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed. 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  spec.nodeTemplate.taints.[N].effect
    string    **Definition** 
    Effect of a Kubernetes taint 
    **Constraints** 
    N/A 
    **Range** 
    **NoSchedule**, **PreferNoSchedule**, and **NoExecute** 
    **Default Value** 
    N/A
  spec.nodeTemplate.waitPostInstallFinish
    boolean    **Definition** 
    Whether pods can be scheduled onto a node before the post-installation script has completed execution during node creation. If this parameter is not specified or is set to **false**, pods can be scheduled to an available node after the Kubernetes node is ready. If this parameter is set to **true**, pods can be scheduled to an available node only after the Kubernetes node is ready and the post-installation script has been executed. 
    
    **Constraints** 
    N/A 
    
    **Range** 
    - **false**: Pods can be scheduled to an available node after the Kubernetes node is ready. 
    - **true**: Pods can be scheduled to an available node only after the Kubernetes node is ready and the post-installation script has been executed. 
    
    **Default Value** 
    false
  spec.nodeTemplate.k8sTags.{*}
    string    **Definition** 
    Defined in key-value pairs. 
    - **Key**: The key must contain 1 to 63 characters that start and end with a letter or digit. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed. A DNS subdomain can be prefixed to a key, for example, **example.com/my-key**, and contain a maximum of 253 characters. 
    - **Value**: The value can be left empty or contain 1 to 63 characters that start and end with a letter or digit. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed. 
    When creating a node, you can specify an initial value for this field, and this field is not returned during query. When creating a node pool, you can specify an initial value in the node template, and this field is returned during query. In other scenarios, this field is not returned during query.
    
    Example: 
    ``` 
    "k8sTags": { 
      "key": "value" 
    } 
    ``` 
    
    **Constraints** 
    A maximum of 20 key-value pairs is allowed.
  spec.nodeTemplate.ecsGroupId
    string    **Definition** 
    ECS group ID. If this parameter is specified, nodes will be created in the specific ECS group. 
    **Constraints** 
    This configuration does not take effect during node pool creation or updates. To ensure that all nodes in a node pool are in the same ECS group, configure **nodeManagement** in the node pool. 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  spec.nodeTemplate.faultDomain
    string    **Definition** 
    Cloud server failure domain. Nodes will be created in the fault domain specified by this parameter. 
    **Constraints** 
    You must specify the ID of the ECS to which the fault domain policy applies and enable the fault domain feature. 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  spec.nodeTemplate.dedicatedHostId
    string    **Definition** 
    ID of the DeH to which nodes will be scheduled 
    **Constraints** 
    This parameter is not supported when you add a node during node pool creation. 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  spec.nodeTemplate.offloadNode
    boolean    **Definition** 
    Whether the node belongs to a CCE Turbo cluster 
    **Constraints** 
    This parameter is not supported when you add a node during node pool creation. 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  spec.nodeTemplate.isStatic
    boolean    **Definition** 
    Whether the node is an accepted node 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  spec.nodeTemplate.userTags.[N].key
    string    Key of the cloud server label. The value cannot start with **CCE-** or **__type_baremetal**.
  spec.nodeTemplate.userTags.[N].value
    string    Value of the cloud server label.
  spec.nodeTemplate.runtime.name
    string    Container runtime:
    - Clusters of v1.25 or earlier: **docker**.
    - Clusters of v1.25 or later: Container runtime varies with the OS. For nodes running EulerOS 2.5 or EulerOS 2.8, the default container runtime is **docker**. For nodes running other OSs, the default container runtime is **containerd**.
  spec.nodeTemplate.runtime.runtimeClass
    string    **Definition**:
    A container runtime type.
    **Constraints**:
    A secure runtime is available only on ECS (PM) nodes in CCE Turbo clusters when containerd is the container runtime.
    **Range**:
    - **runc**: standard runtime.
    - **kata**: secure runtime. It requires C6 or C7 series ECSs (PMs) running EulerOS 2.10.
    - **kuasar-vmm**: secure runtime v2. KC2, KI2, C7 and AC8H series ECSs (PMs) running HCE 2.0 are supported. The cluster version must be v1.28.15-r70, v1.29.15-r30, v1.30.14-r30, v1.31.10-r30, v1.32.6-r30, v1.33.5-r20, or later.
    
    **Default value**:
    runc
  spec.nodeTemplate.initializedConditions.[N]
    array<string>    **Definition** 
    Custom initialization flag, which is left empty by default. 
    
    Before CCE nodes are initialized, **node.cloudprovider.kubernetes.io/uninitialized** is added to the nodes to prevent pods from being scheduled to these nodes. When creating a node, you can configure the **initializedConditions** parameter to control the taint removal time. By default, the timeout period is not configured. 
    
    Example: 
    1. Create a node and add **"initializedConditions": ["CCEInitial", "CustomedInitial"]**. 
    2. After custom initialization is complete, CCE will call a Kubernetes API (for example, **PATCH /v1/nodes/{node_ip}/status**) to update the node **conditions** and add two flags whose **type** values are **CCEInitial** and **CustomedInitial**, respectively, and both **status** values are **True**. 
    ``` 
    status: 
      conditions: 
      - type: CCEInitial 
        status: 'True' 
      - type: CustomedInitial 
        status: 'True' 
    ``` 
    3. CCE polls **status.Conditions** of nodes to check whether there are **conditions** whose **type** is **CCEInitial** or **CustomedInitial**. If such conditions exist and their statuses are **True**, the node initialization is complete and the initialization taint will be removed. 
    4. **initializedConditions** allows you to configure a timeout interval during node creation. For example, **"initializedConditions": ["CCEInitial:15m", "CustomedInitial:15m"]** indicates that the timeout interval is 15 minutes. After the timeout interval is reached, the initialization conditions will be automatically ignored and the initialization taint will be removed when CCE polls the node. 
    
    **Constraints** 
    - The timeout interval in **initializedConditions** ranges from 1 to 99 in the unit of seconds. 
    - Each value must be between 1 and 20 characters long and can only contain letters and digits. 
    - The maximum number of flags cannot exceed 2. 
    - The unit of the timeout interval is minute (m).
  spec.nodeTemplate.extendParam.ecs:performancetype
    string    **Definition** 
    Type of an ECS flavor. This field is returned in the response. 
    **Constraints** 
    N/A 
    **Range**:
    Refer to the description of the **ecs:performancetype** parameter in "Listing Flavor Details and Extended Information" of the ECS API Reference to understand the ECS flavor types.
    [For details, see [Querying Details About Flavors and Extended Flavor Information](https://support.huaweicloud.com/en-us/api-ecs/en-us_topic_0020212656.html)](tag:hws)
    [For details, see [Listing Flavor Details and Extended Information](https://support.huaweicloud.com/intl/en-us/api-ecs/en-us_topic_0020212656.html)](tag:hws_hk)
  spec.nodeTemplate.extendParam.orderID
    string    **Definition** 
    Order ID 
    **Constraints** 
    This parameter is included in the responses only during node creation if the node is billed on a yearly/monthly basis with auto payment enabled. It is not returned in the responses related to node pools. 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  spec.nodeTemplate.extendParam.productID
    string    **Definition** 
    Product ID 
    **Constraints** 
    This parameter is included in the responses if the node is billed on a yearly/monthly basis with auto payment enabled or the node pool is billed on a yearly/monthly basis. 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  spec.nodeTemplate.extendParam.maxPods
    integer    Maximum number of pods that can be created on a node, including the default system pods. Typically, the value ranges from 16 to 256. For nodes using secure runtime v2 (kuasar-vmm), the value ranges from 16 to 1024.
    
    This limit prevents the node from being overloaded of pods.
    
    The number of pods that can be created on a node is determined by multiple parameters. For details, see [Maximum Number of Pods That Can Be Created on a Node](maxPods.xml).
  spec.nodeTemplate.extendParam.periodType
    string    - **month**: The unit is month.
    - **year**: The unit is year.
    > This field is valid and mandatory only when **billingMode** is set to **1** (yearly/monthly billing) or **2** (yearly/monthly billing with auto renewal enabled) (discarded).
  spec.nodeTemplate.extendParam.periodNum
    integer    Subscription duration. The value can be:
    - If **periodType** is **month**, the value ranges from **1** to **9**.
    - If **periodType** is **year**, the value is **1**.
    > This field is valid and mandatory when **billingMode** is set to **1** or **2** (discarded).
  spec.nodeTemplate.extendParam.isAutoRenew
    string    Whether auto renewal is enabled.
    - **true**: Auto renewal is enabled.
    - **false**: Auto renewal is not enabled.
    > This field is valid when **billingMode** is set to **1** or **2** (discarded). If not specified, auto renewal is not enabled.
  spec.nodeTemplate.extendParam.isAutoPay
    string    Whether to deduct fees automatically.
    
    - **true**: Enable automatic fee deduction.
    - **false**: Do not enable automatic fee deduction.
    
    > This field is valid when **billingMode** is set to **1** or **2** (discarded). If not specified when **billingMode** is set to **1**, auto fee deduction is not enabled. (Discarded: If not specified when **billingMode** is set to **2**, auto fee deduction is enabled.)
  spec.nodeTemplate.extendParam.DockerLVMConfigOverride
    string    Docker data disk configuration item. (This parameter has been discarded. Use the **storage** field instead.) Example default configuration:
    
    ```
    "DockerLVMConfigOverride":"dockerThinpool=vgpaas/90%VG;kubernetesLV=vgpaas/10%VG;diskType=evs;lvType=linear"
    ```
    
    By default, if no VD disk is available, an error occurs because the data disk fails to be found. Set **diskType** based on the actual drive letter type.
    The following fields are included:
      - **userLV** (optional): size of the user space, for example, **vgpaas/20%VG**.
      - **userPath** (optional): mount path of the user space, for example, **/home/wqt-test**.
      - **diskType**: disk type. Currently, only **evs**, **hdd**, and **ssd** are supported.
      - **lvType**: type of a logic volume. The value can be **linear** or **striped**.
      - **dockerThinpool**: Docker space size, for example, **vgpaas/60%VG**.
      - **kubernetesLV**: kubelet space size, for example, **vgpaas/20%VG**.
  spec.nodeTemplate.extendParam.dockerBaseSize
    integer    **Definition** 
    Available disk space of a single container on a node (unit: G). 
    This parameter has been deprecated. Use **containerBaseSize**. For details about how to allocate the space for the container runtime, see [Data Disk Space Allocation](cce_01_0341.xml). 
    **Constraints** 
    - When Device Mapper is used, it is recommended that **dockerBaseSize** be set to a value less than or equal to 80 GiB. If the value is too large, the container runtime may fail to be started due to long initialization. If there are special requirements for the container disk space, you can mount external or local storage. 
    - **dockerBaseSize** takes effect only on nodes running EulerOS[ or Huawei Cloud EulerOS 2.0](tag:hws,hws_hk,ctc,cmcc) in clusters of v1.19.16-r0, v1.21.3-r0, v1.23.3-r0, or later.
    
    **Range** 
    10 to 500 
    **Default Value** 
    If the value is not specified or is set to **0**, the default value is used. 
    - The default value is **10** in Device Mapper mode. 
    - In OverlayFS mode, no fixed upper limit is imposed on the available space of a single container.
  spec.nodeTemplate.extendParam.containerBaseSize
    integer    **Details**: 
    Available disk space of a single container on a node (unit: G). 
    For details about how to allocate the space for the container runtime, see [Space Allocation of a Data Disk](cce_01_0341.xml).
    **Constraints**: 
    - When Device Mapper is used, it is recommended that **containerBaseSize** be set to a value less than or equal to 80 GiB. If the value is too large, the container runtime may fail to be started due to long initialization. If there are special requirements for the container disk space, you can mount an external or local storage device. In new versions, the Device Mapper mode is used only by BMSs in the same resource pool and is being deprecated. 
    - The **containerBaseSize** setting takes effect only on nodes running EulerOS[ or Huawei Cloud EulerOS 2.0](tag:hws,hws_hk,ctc,cmcc) in clusters of the new version (v1.23.14-r0, v1.25.9-r0, v1.27.6-r0, v1.28.4-r0 or later). 
    - This parameter cannot be updated when a node pool is being updated. 
    
    **Options**: 
    10 to 500 
    **Default value**: 
    If the value is not specified or is set to 0, the default value is used. 
    - The default value is **10** in Device Mapper mode. 
    - In OverlayFS mode, the available space of a single container is not limited by default.
  spec.nodeTemplate.extendParam.offloadNode
    string    Whether the node belongs to a CCE Turbo cluster.
  spec.nodeTemplate.extendParam.publicKey
    string    **Definition** 
    Public key of a node, which is used for SSH key login 
    **Constraints** 
    - This parameter is invalid if you use a key pair to log in to the node. 
    - This parameter cannot be configured during node pool creation and updates. 
    
    **Range** 
    N/A 
    **Default Value** 
    N/A
  spec.nodeTemplate.extendParam.alpha.cce/preInstall
    string    Pre-installation script.
    > The input value must be Base64-encoded. (Command: echo -n "Content to be encoded" | base64)
  spec.nodeTemplate.extendParam.alpha.cce/postInstall
    string    Post-installation script.
    > The input value must be Base64-encoded. (Command: echo -n "Content to be encoded" | base64)
  spec.nodeTemplate.extendParam.alpha.cce/NodeImageID
    string    **Definition**:
    Private image ID of a node, which is obtained from the IMS console. This parameter is required when private images are used. 
    **Constraints**:
    N/A
    [> - If the **securityReinforcementType** parameter in **extendParam** is set to **cybersecurity**, security hardening will be enabled for the node. In this case, the node OS must be Huawei Cloud EulerOS 2.0.](tag:hws)
    
    **Range**:
    N/A 
    **Default Value**:
    N/A
  spec.nodeTemplate.extendParam.nicMultiqueue
    string    - Number of ENI queues. Example setting:
    
    ```
    "[{\"queue\":4}]"
    ```
    
    The following fields are included:
    - **queue**: number of ENI queues.
    - This field can be configured only for BMS nodes in a CCE Turbo cluster.
    - Supported proportions are {"1":128, "2":92, "4":92, "8":32, "16":16, "28":9}. That is, if there is one queue, a maximum of 128 ENIs can be bound. If there are two queues, a maximum of 92 ENIs can be bound for two queues.
    - A larger number of ENI queues indicates higher performance but fewer ENIs can be bound. The queue settings cannot be changed after the node pool is created.
  spec.nodeTemplate.extendParam.nicThreshold
    string    - ENI pre-binding thresholds. Example setting:
    ```
    "0.3:0.6"
    ```
      - Low threshold (L): determines the minimum number of pre-bound ENIs (Min). Formula: Min = Total number of ENIs of the node x L
      - High threshold (H): determines the maximum number of pre-bound ENIs (Max). Formula: Max = Total number of ENIs of the node x H
      - Number of ENIs bound to a BMS node (B) and number of ENIs being used by pods (U): U + Min < B < U + Max
      - If the number of pre-bound ENIs on a BMS node is smaller than the minimum allowed, the system will bind more ENIs to make the numbers equal.
      - If the number of pre-bound ENIs on a BMS node is larger than the maximum allowed, the system periodically unbinds ENIs (about every 2 minutes) to make the numbers equal.
      - Both the thresholds are one-decimal-place values ranging from 0.0 to 1.0. The low threshold must be smaller than or equal to the high one.
    - This field can be configured only for BMS nodes in a CCE Turbo cluster.
    - Pre-binding ENIs can speed up workload creation but occupies IP addresses.
  spec.nodeTemplate.extendParam.chargingMode
    integer    Billing mode of a node. This parameter has been deprecated. Use the **billingMode** parameter in **NodeSpec**.
  spec.nodeTemplate.extendParam.marketType
    string    **Details**:
    When creating a spot ECS, this parameter should be set to **spot**. 
    **Constraints**: This parameter is valid only when **billingMode** is set to **0**. 
    **Options**: 
    N/A 
    **Default value**:
    N/A
  spec.nodeTemplate.extendParam.spotPrice
    string    **Details**: 
    The highest price per hour a user accepts for a spot ECS 
    **Constraints**: 
    - This parameter takes effect only when **billingMode** is set to **0** and **marketType** is set to **spot**. 
    - When **billingMode** is set to **0** and **marketType** is set to **spot**, if **spotPrice** is not specified, the pay-per-use price is used by default. 
    - The **spotPrice** value must be less than or equal to the pay-per-use price and greater than or equal to the ECS market price. 
    
    **Options**: 
    N/A 
    **Default value**: 
    N/A
  spec.nodeTemplate.extendParam.agency_name
    string    Specifies the IAM agency name.
    
    An agency is created by a tenant administrator on IAM to provide temporary credentials for CCE nodes to access cloud services.
  spec.nodeTemplate.extendParam.kubeReservedMem
    integer    Reserved memory of nodes, reserved values for kubernetes components.
  spec.nodeTemplate.extendParam.systemReservedMem
    integer    Reserved memory of nodes, reserved values for system components.
  spec.nodeTemplate.extendParam.init-node-password
    string    **Definition** 
    Node password. If this parameter is used only in a response, asterisks (*) are displayed. It is not returned in the responses related to node pools. 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  spec.nodeTemplate.extendParam.securityReinforcementType
    string    **Details**: 
    Security hardening type of a node. DJCP 2.0 level 3 security hardening can only be performed on Huawei Cloud EulerOS 2.0 images. DJCP checks identity authentication, access control, security audit, intrusion prevention, and malicious code prevention and hardens security. [For details, see [Overview of Huawei Cloud EulerOS 2.0 Images Based on DJCP 2.0 Level 3 Security Hardening](https://support.huaweicloud.com/en-us/productdesc-hce/hce_sec_0001.html).](tag:hws) 
    If this parameter is not specified, the original value is used. For example, If security hardening has been set up for a Huawei Cloud EulerOS 2.0 image and you do not specify this parameter when updating a node pool, the security hardening configuration will remain unchanged. To remove the security hardening configuration, set this parameter to **null**. 
    **Constraints**: 
    None 
    **Options**: 
    - Empty: Security hardening is not enabled. 
    - **cybersecurity**: Security hardening is enabled. 
    
    **Default value**: 
    N/A
  spec.nodeTemplate.extendParam.serverMetadataHttpTokens
    string    **Details**:
    Specifies whether the token is optional. The default value is optional.
    **Constraints**:
    N/A
    **Options**:
    - optional：The token is optional.
    - required：The token is required, which means IMDS v1 is disabled and IMDS v2 is enabled.
    
    **Default value**:
    optional
  spec.nodeTemplate.hostnameConfig.type
    string    Configuration type of the Kubernetes node name. The default value is privateIp.
    
    -  privateIp: The Kubernetes node is named after its IP address.
    -  cceNodeName: The Kubernetes node is named after the CCE node.
    
    > - For a node which is configured using cceNodeName, the name is the same as the Kubernetes node name and the ECS name. The node name cannot be changed. If the ECS name is changed on the ECS console, the node name will retain unchanged after ECS synchronization.
    > - For a node which is configured using cceNodeName, to avoid a conflict between Kubernetes nodes, the system automatically adds a suffix to each node name. The suffix is in the format of A hyphen (-) Five random characters. The value of the random characters is a lowercase letter or a digit ranging from 0 to 9.
  spec.nodeTemplate.serverEnterpriseProjectID
    string    **Definition** 
    Enterprise project ID of a server. CCE does not support features provided by EPS. This field is used only for synchronizing enterprise project IDs of servers. 
    **Constraints** 
    To create a node or node pool, you can specify an existing enterprise project for it. If this field is left empty, it inherits the enterprise project attributes of the cluster that runs the node or node pool. When updating a node pool, any configuration modifications you made will apply only to new nodes. You need to modify the enterprise projects of existing nodes on the EPS console. 
    **Range** 
    N/A 
    **Default Value** 
    If no value is specified during the update, this field will not be updated. If this parameter is left empty, the cluster enterprise project is returned.
  spec.nodeTemplate.partition
    string    **Definition** 
    Zone that a node belongs to. It can be the central cloud[ or an [edge site](https://support.huaweicloud.com/en-us/usermanual-cloudpond/ies_02_0401.html).](tag:hws)[ or an [edge site](https://support.huaweicloud.com/intl/en-us/usermanual-cloudpond/ies_02_0401.html).](tag:hws_hk) 
    **Constraints** 
    This field can be specified only for CCE Turbo clusters that support distributed clouds. 
    **Range** 
    - **center**: central cloud 
    - AZ ID of the edge site 
    
    **Default Value** 
    N/A
  spec.nodeTemplate.configurationsOverride.[N].name
    string    Component name.
  spec.nodeTemplate.configurationsOverride.[N].configurations.[N].name
    string    **Definition**: 
    Component configuration parameters. 
    
    [For details about the components and parameters that can be configured for the current cluster, see [Modifying CCE Cluster Configurations](https://support.huaweicloud.com/en-us/usermanual-cce/cce_10_0213.html). For details about the components and parameters that can be configured for the current node pool, see [Modifying Node Pool Configurations](https://support.huaweicloud.com/en-us/usermanual-cce/cce_10_0652.html).](tag:hws) 
    [For details about the components and parameters that can be configured for the current cluster, see [Modifying CCE Cluster Configurations](https://support.huaweicloud.com/intl/en-us/usermanual-cce/cce_10_0213.html). For details about the components and parameters that can be configured for the current node pool, see [Modifying Node Pool Configurations](https://support.huaweicloud.com/intl/en-us/usermanual-cce/cce_10_0652.html).](tag:hws_hk) 
    **Constraints**: 
    If you specify a component or parameter that is not supported, the configuration item will be ignored. 
    **Options**: 
    N/A 
    **Default value**: 
    N/A
  spec.nodeTemplate.configurationsOverride.[N].configurations.[N].value
    object    **Definition**: 
    Component configuration parameters. 
    
    [For details about the components and parameters that can be configured for the current cluster, see [Modifying CCE Cluster Configurations](https://support.huaweicloud.com/en-us/usermanual-cce/cce_10_0213.html). For details about the components and parameters that can be configured for the current node pool, see [Modifying Node Pool Configurations](https://support.huaweicloud.com/en-us/usermanual-cce/cce_10_0652.html).](tag:hws) 
    [For details about the components and parameters that can be configured for the current cluster, see [Modifying CCE Cluster Configurations](https://support.huaweicloud.com/intl/en-us/usermanual-cce/cce_10_0213.html). For details about the components and parameters that can be configured for the current node pool, see [Modifying Node Pool Configurations](https://support.huaweicloud.com/intl/en-us/usermanual-cce/cce_10_0652.html).](tag:hws_hk) 
    **Constraints**: 
    If you specify a component or parameter that is not supported, the configuration item will be ignored. 
    **Options**: 
    N/A 
    **Default value**: 
    N/A
  spec.nodeTemplate.nodeNameTemplate.nodeNamePrefix
    string    **Definition** 
    Node name prefix. If this parameter is left empty or set to the default value, no prefix will be added to the node name. 
    **Constraints** 
    Only lowercase letters, digits, hyphens (-), and periods (.) are allowed. The value must start with a lowercase letter and comply with the DNS subdomain naming rules defined in [RFC 1123](https://tools.ietf.org/html/rfc1123). 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  spec.nodeTemplate.nodeNameTemplate.nodeNameSuffix
    string    **Definition** 
    Node name suffix. If this parameter is left empty or set to the default value, no suffix will be added to the node name. 
    **Constraints** 
    Only lowercase letters, digits, hyphens (-), and periods (.) are allowed. The suffix must end with a lowercase letter or digit and comply with the DNS subdomain naming rules defined in [RFC 1123](https://tools.ietf.org/html/rfc1123). 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  spec.initialNodeCount
    integer    Initial number of nodes for the node pool. When queried, the value is the number of target nodes in the node pool.
  spec.autoscaling.enable
    boolean    Whether to enable auto scaling.
  spec.autoscaling.minNodeCount
    integer    Minimum number of nodes allowed if auto scaling is enabled. The value cannot be greater than the maximum number of nodes allowed by the cluster specifications.
  spec.autoscaling.maxNodeCount
    integer    Maximum number of nodes allowed if auto scaling is enabled. This value must be greater than or equal to the value of **minNodeCount** and cannot exceed the maximum number of nodes in the cluster specifications.
  spec.autoscaling.scaleDownCooldownTime
    integer    Interval between two scaling operations, in minutes. During this period, nodes added after a scale-up will not be deleted.
  spec.autoscaling.priority
    integer    Weight of a node pool. A node pool with a higher weight has a higher priority during scaling.
  spec.autoscaling.scaleDownUnneededTime
    integer    **Details**: 
    How long a node should be unneeded before it is eligible for scale in. This parameter specifies the duration during which a node is in the unneeded state before the scale-in operation can be performed. CCE Cluster Autoscaler scales in the node only when the node is not needed for a specified period. This prevents frequent scale-in triggered by temporary resource fluctuations and improves system stability. If this parameter is not specified, the CCE Cluster Autoscaler add-on uses the default time threshold. 
    **Constraints**: 
    None 
    **Options**: 
    0 to 2147483647 
    > Note: If the parameter is set to **-1**, it indicates that the value is empty. 
    
    **Default value**: 
    This parameter is left empty by default.
  spec.autoscaling.scaleDownUtilizationThreshold
    number    **Details**: 
    Scale-in utilization threshold of a node, which is defined by the total CPU or memory resources used by all running pods on the node divided by the total available resources of the node. If the calculated value falls below the specified threshold, the node becomes eligible for scale-in. For example, setting this parameter to **0.3** means that if the resource utilization on a node drops below 30%, the node will be scaled in. If this parameter is not specified, the CCE Cluster Autoscaler add-on will use the default utilization threshold. 
    **Constraints**: 
    None 
    **Options**: 
    0 to 1 
    > Note: If the parameter is set to **-1**, it indicates that the value is empty. 
    
    **Default value**: 
    This parameter is left empty by default.
  spec.repairPolicy.enable
    boolean    **Definition**
     Whether to enable the self-healing policy configured in **policy** when the system and Kubernetes component are abnormal 
     **Constraints** 
     N/A 
     **Range** 
     - **false**: Use the basic self-healing policy. 
     - **true**: Use the self-healing policy configured in **policy**. 
     
     **Default Value** 
     false
  spec.repairPolicy.policy
    string    **Definition** 
    Recovery policy for node self-healing 
    **Constraints** 
    - This parameter is mandatory when **enable** is set to **true**. 
    - This parameter is invalid when **enable** is set to **false**. Any value entered will not take effect, and the system uses the basic self-healing policy. 
    **Range** 
    - **restartNode**: When the system and Kubernetes components are abnormal, the node can be restarted for self-healing.
    
    **Default Value**
    N/A
  spec.nodeManagement.serverGroupReference
    string    **Details**: 
    A cloud server group ID. If this parameter is specified, the cloud server group will be associated with the target node pool, and all nodes in the node pool will be created in this cloud server group. After a cloud server group is associated with a node pool, the number of nodes in the node pool cannot exceed the number of cloud servers that can be added to the cloud server group, or the node pool cannot be scaled out. 
    > - After a cloud server group is associated with a node pool, the cloud servers added to the cloud server group will be distributed in strict accordance with the affinity policy and the maximum number of nodes in the node pool will be limited. The anti-affinity capabilities are available during cloud server creation on ECS. If your goal is to enhance service reliability by distributing cloud servers across different hosts and you do not want the number of nodes to be restricted by cloud server groups, you are advised not to associate cloud server groups with any node pools. 
    > - A cloud server group can be disassociated from the node pool. After the change, the existing nodes will remain in the original cloud server group, and no new nodes will be added to the cloud server group. If the node pool is empty, you can associate a new cloud server group with the node pool or change the associated cloud server group. 
    
    **Constraints**: 
    If a cloud server group is specified, the number of nodes in the node pool cannot exceed the group quota. 
    **Options**: 
    - If this parameter is not specified or left blank, the cloud server group will be disassociated from the node pool. 
    - A cloud server group ID: The cloud server group associated with the node pool will be changed to a specified one. 
    
    **Default value**: 
    N/A
  spec.podSecurityGroups.[N].id
    string    **Definition** 
    ID of the container security group on a node 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  spec.extensionScaleGroups.[N].metadata.uid
    string    **Definition** 
    Extended scaling group UUID. 
    **Constraints** 
    - The value is automatically generated when the node pool is created. A user-defined value will not take effect. 
    - If this parameter is specified when a node pool is updated, the specified scaling group is updated. 
    - If this parameter is not specified when a node pool is updated, the current scaling group will be deleted, and a new scaling group will be created. 
    
    **Range** 
    N/A 
    **Default Value** 
    N/A
  spec.extensionScaleGroups.[N].metadata.name
    string    **Details**: 
    Name of an extended scaling group 
    **Constraints**: 
    The value cannot be **default**. 
    **Options**: 
    Enter 1 to 56 characters starting with a lowercase letter and ending with a lowercase letter or digit. Only digits, lowercase letters, and hyphens (-) are allowed. 
    **Default value**: 
    N/A
  spec.extensionScaleGroups.[N].spec.flavor
    string    Node flavor
  spec.extensionScaleGroups.[N].spec.az
    string    AZ of a node. If this parameter is not specified or left blank, the default scaling group configurations take effect.
  spec.extensionScaleGroups.[N].spec.capacityReservationSpecification.id
    string    Private pool ID. The parameter value can be ignored when **preference** is set to **none**.
  spec.extensionScaleGroups.[N].spec.capacityReservationSpecification.preference
    string    Capacity of a private storage pool. If the value is **none**, the capacity reservation is not specified. If the value is **targeted**, the capacity reservation is specified. In this case, the ID cannot be left blank.
  spec.extensionScaleGroups.[N].spec.autoscaling.enable
    boolean    Whether to enable auto scaling for a scaling group. This function is disabled by default.
  spec.extensionScaleGroups.[N].spec.autoscaling.extensionPriority
    integer    Priority of a scaling group. If no value is specified for this parameter, it defaults to **0**. A higher value indicates a greater priority.
  spec.extensionScaleGroups.[N].spec.autoscaling.minNodeCount
    integer    Minimum number of nodes in a scaling group during auto scaling. The value must be greater than **0**.
  spec.extensionScaleGroups.[N].spec.autoscaling.maxNodeCount
    integer    Maximum number of nodes that can be retained in a scaling group during auto scaling. The value must be greater than or equal to that of **minNodeCount**, and can neither be greater than the maximum number of nodes allowed by the cluster nor the maximum number of nodes in the node pool
  spec.customSecurityGroups.[N]
    array<string>    Custom security group settings for a node pool. New nodes scaled out in a node pool can be bound to a specified security group.
    
    - Specifying no security group ID will add the new nodes to the default security group of the worker nodes.
    
    - Specifying a valid security group ID will put new nodes in that security group.
    
    - When specifying a security group, do not modify the rules of the port on which CCE running depends.[ For details, see [How Do I Harden the Automatically Created Security Group Rules for CCE Cluster Nodes](https://support.huaweicloud.com/en-us/cce_faq/cce_faq_00265.html).](tag:hws)[ For details, see [How Do I Harden the Automatically Created Security Group Rules for CCE Cluster Nodes](https://support.huaweicloud.com/intl/en-us/cce_faq/cce_faq_00265.html).](tag:hws_hk)
  spec.taintPolicyOnExistingNodes
    string    **Definition**: 
    Taint synchronization policy of existing nodes. 
    **Constraints**: 
    N/A 
    **Options**: 
    - **ignore**: The taints of existing nodes in a node pool will not be updated synchronously. 
    - **refresh**: The taints of existing nodes in a node pool will be updated synchronously. 
    
    **Default value**: 
    refresh
  spec.labelPolicyOnExistingNodes
    string    **Definition**: 
    Label synchronization policy of existing nodes. 
    **Constraints**: 
    N/A 
    **Options**: 
    - **ignore**: The labels of existing nodes in a node pool will not be updated synchronously. 
    - **refresh**: The labels of existing nodes in a node pool will be updated synchronously. 
    
    **Default value**: 
    refresh
  spec.userTagsPolicyOnExistingNodes
    string    **Definition**: 
    Resource tag synchronization policy of existing nodes. 
    **Constraints**: 
    N/A 
    **Options**: 
    - **ignore**: The resource tags of existing nodes in a node pool will not be updated synchronously. 
    - **refresh**: The resource tags of existing nodes in a node pool will be updated synchronously. 
    
    **Default value**: 
    ignore
  status.currentNode
    integer    Total number of nodes in the current node pool (excluding the nodes that are being deleted)
  status.creatingNode
    integer    Number of nodes in the creation process in the node pool
  status.deletingNode
    integer    Number of nodes being deleted in the current node pool.
  status.activeNode
    integer    **Definition**:
    Number of ready nodes in the current node pool
    **Range**:
    N/A
  status.configurationSyncedNodeCount
    integer    **Details**: 
    The number of nodes specified in the node pool configuration has been synchronized in the current node pool. 
    **Constraints**:
    None 
    **Options**:
    None 
    **Default value**:
    N/A
  status.phase
    string    Node pool status.
    - Null: available (the number of current nodes in the node pool has reached the expected value, and no node scaling is being performed.)
    - Synchronizing: scaling in progress (the number of current nodes in the node pool does not reach the expected value and no node scaling is being performed.)
    - Synchronized: pending scaling (the number of current nodes in the node pool does not reach the expected value, or node scaling is being performed.)
    - SoldOut: The node pool cannot be scaled out. (This field is used in multiple scenarios, for example, resources in the node pool have been sold out or the resource quota is insufficient.)
    > This node pool status has been discarded and is reserved only for compatibility. You are not advised to use it. The replacements are as follows:
    > - Node pool scaling status: You can obtain accurate status of the current node pool based on parameters such as **currentNode**, **creatingNode**, or **deletingNode**.
    > - Node pool scale-out: You can use **conditions** to obtain the detailed status of a node pool. **Scalable** can replace **SoldOut**.
    - **Deleting**: The object is being deleted.
    - **Error**: An error occurs.
  status.conditions.[N].type
    string    **Definition** 
    Status type 
    **Constraints** 
    N/A 
    **Range** 
    - **TaintSynchronizing**: The node pool is synchronizing Kubernetes taints for its nodes. This status does not impact the scale-out behavior of the node pool. (It only applies to node pools and is not present in the scaling groups.) 
    - **LabelSynchronizing**: The node pool is synchronizing Kubernetes labels for its nodes. This status does not impact the scale-out behavior of the node pool. (It only applies to node pools and is not present in the scaling groups.) 
    - **UserTagsSynchronizing**: The node pool is synchronizing Kubernetes resource tags for its nodes. This status does not impact the scale-out behavior of the node pool. (It only applies to node pools and is not present in the scaling groups.) 
    - **ConfigurationSynchronizing**: The node pool is synchronizing settings for its nodes. This status does not impact the scale-out behavior of the node pool. (It only applies to node pools and is not present in the scaling groups.) 
    - **Scalable**: specifies whether a node pool/scaling group can be scaled out. If the status is **False**, node pool scale-out will not be triggered again. 
    - **QuotaInsufficient**: Quotas on which node pool/scaling group scale-out depends are insufficient, affecting the node pool scale-out status. 
    - **ResourceInsufficient**: Resources on which node pool/scaling group scale-out depends are insufficient, affecting the node pool scale-out status. 
    - **UnexpectedError**: The node pool/scaling group fails to be scaled out due to unexpected reasons, affecting the node pool scale-out status. 
    [- **LockedByOrder**: The scaling group is locked due to a pending order. The value of **Reason** is the ID of the order.](tag:hws,hws_hk)
    - **Error**: There is an error in the node pool/scaling group. The error is typically triggered by a deletion failure. 
    - **UnexpectedPeriodNodesIncluded**: The pay-per-use node pool contains a yearly/monthly node. This status has been deprecated. 
    
    **Default Value** 
    N/A
  status.conditions.[N].status
    string    **Definition**
    Current status of the condition 
    **Constraints** 
    N/A 
    **Range** 
    - **True**: The current status is met. 
    - **False**: The current status is not met. 
    
    **Default Value** 
    N/A
  status.conditions.[N].lastProbeTime
    string    Time when the status was last checked
  status.conditions.[N].lastTransitTime
    string    Time when the status was last changed
  status.conditions.[N].reason
    string    Reason why the status was last changed
  status.conditions.[N].message
    string    Detailed condition description
  status.scaleGroupStatuses.[N].name
    string    Name of the scaling group.
  status.scaleGroupStatuses.[N].uid
    string    UUID of the scaling group.
  status.scaleGroupStatuses.[N].creationTimestamp
    string    The time when the scaling group was created.
  status.scaleGroupStatuses.[N].updateTimestamp
    string    The time when the scaling group was last updated.
  status.scaleGroupStatuses.[N].phase
    string    Scaling group status.
    - Null: available (the number of current nodes in the scaling group has reached the expected value, and no node scaling is being performed.)
    - Synchronizing: scaling in progress (the number of current nodes in the scaling group does not reach the expected value and no node scaling is being performed.)
    - Synchronized: pending scaling (the number of current nodes in the scaling group does not reach the expected value, or node scaling is being performed.)
    - SoldOut: The scaling group cannot be scaled out. (This field is used in multiple scenarios, for example, resources in the scaling group have been sold out or the resource quota is insufficient.)
    > This scaling group status has been discarded and is reserved only for compatibility. You are not advised to use it. The replacements are as follows:
    > - Scaling group scaling status: You can obtain accurate status of the current node pool based on parameters such as **desiredNodeCount**, **existingNodeCount**, or **upcomingNodeCount**.
    > - Scaling group scale-out: You can use **conditions** to obtain the detailed status of a scaling group. **Scalable** can replace **SoldOut**.
    - **Deleting**: The object is being deleted.
    - **Error**: An error occurs.
  status.scaleGroupStatuses.[N].desiredNodeCount
    integer    Expected number of nodes.
  status.scaleGroupStatuses.[N].unpaidScaleNodeCount
    integer    Number of nodes to be paid.
  status.scaleGroupStatuses.[N].activeNodeCount
    integer    **Definition**:
    Number of ready nodes in the scaling group
    **Range**:
    N/A
  status.scaleGroupStatuses.[N].existingNodeCount.postPaid
    integer    Number of pay-per-use nodes.
  status.scaleGroupStatuses.[N].existingNodeCount.prePaid
    integer    Number of yearly/monthly nodes.
  status.scaleGroupStatuses.[N].existingNodeCount.total
    integer    Total number of pay-per-use and yearly/monthly nodes.
  status.scaleGroupStatuses.[N].upcomingNodeCount.postPaid
    integer    Number of pay-per-use nodes.
  status.scaleGroupStatuses.[N].upcomingNodeCount.prePaid
    integer    Number of yearly/monthly nodes.
  status.scaleGroupStatuses.[N].upcomingNodeCount.total
    integer    Total number of pay-per-use and yearly/monthly nodes.
  status.scaleGroupStatuses.[N].scaleDownDisabledNodeCount
    integer    Number of nodes that cannot be scaled in.
  status.scaleGroupStatuses.[N].conditions.[N].type
    string    **Definition** 
    Status type 
    **Constraints** 
    N/A 
    **Range** 
    - **TaintSynchronizing**: The node pool is synchronizing Kubernetes taints for its nodes. This status does not impact the scale-out behavior of the node pool. (It only applies to node pools and is not present in the scaling groups.) 
    - **LabelSynchronizing**: The node pool is synchronizing Kubernetes labels for its nodes. This status does not impact the scale-out behavior of the node pool. (It only applies to node pools and is not present in the scaling groups.) 
    - **UserTagsSynchronizing**: The node pool is synchronizing Kubernetes resource tags for its nodes. This status does not impact the scale-out behavior of the node pool. (It only applies to node pools and is not present in the scaling groups.) 
    - **ConfigurationSynchronizing**: The node pool is synchronizing settings for its nodes. This status does not impact the scale-out behavior of the node pool. (It only applies to node pools and is not present in the scaling groups.) 
    - **Scalable**: specifies whether a node pool/scaling group can be scaled out. If the status is **False**, node pool scale-out will not be triggered again. 
    - **QuotaInsufficient**: Quotas on which node pool/scaling group scale-out depends are insufficient, affecting the node pool scale-out status. 
    - **ResourceInsufficient**: Resources on which node pool/scaling group scale-out depends are insufficient, affecting the node pool scale-out status. 
    - **UnexpectedError**: The node pool/scaling group fails to be scaled out due to unexpected reasons, affecting the node pool scale-out status. 
    [- **LockedByOrder**: The scaling group is locked due to a pending order. The value of **Reason** is the ID of the order.](tag:hws,hws_hk)
    - **Error**: There is an error in the node pool/scaling group. The error is typically triggered by a deletion failure. 
    - **UnexpectedPeriodNodesIncluded**: The pay-per-use node pool contains a yearly/monthly node. This status has been deprecated. 
    
    **Default Value** 
    N/A
  status.scaleGroupStatuses.[N].conditions.[N].status
    string    **Definition**
    Current status of the condition 
    **Constraints** 
    N/A 
    **Range** 
    - **True**: The current status is met. 
    - **False**: The current status is not met. 
    
    **Default Value** 
    N/A
  status.scaleGroupStatuses.[N].conditions.[N].lastProbeTime
    string    Time when the status was last checked
  status.scaleGroupStatuses.[N].conditions.[N].lastTransitTime
    string    Time when the status was last changed
  status.scaleGroupStatuses.[N].conditions.[N].reason
    string    Reason why the status was last changed
  status.scaleGroupStatuses.[N].conditions.[N].message
    string    Detailed condition description
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "apiVersion": "v3",
  "kind": "NodePool",
  "metadata": {
    "name": "lc-it-nodepool-79796",
    "uid": "99addaa2-69eb-11ea-a592-0255ac1001bb"
  },
  "spec": {
    "autoscaling": {
      "maxNodeCount": 1
    },
    "nodeManagement": {},
    "nodeTemplate": {
      "az": "******",
      "billingMode": 0,
      "dataVolumes": [
        {
          "extendParam": {
            "useType": "docker"
          },
          "size": 100,
          "volumetype": "SAS"
        }
      ],
      "extendParam": {
        "alpha.cce/NodeImageID": "",
        "alpha.cce/postInstall": "",
        "alpha.cce/preInstall": "",
        "maxPods": 110
      },
      "flavor": "s6.large.2",
      "k8sTags": {
        "cce.cloud.com/cce-nodepool": "lc-it-nodepool-79796"
      },
      "login": {
        "sshKey": "KeyPair-001"
      },
      "nodeNicSpec": {
        "primaryNic": {
          "subnetId": "7e767d10-7548-4df5-ad72-aeac1d08bd8a"
        }
      },
      "os": "EulerOS 2.5",
      "publicIP": {
        "bandwidth": {
          "chargemode": "bandwidth",
          "sharetype": "PER",
          "size": 5
        },
        "iptype": "5_g-vm"
      },
      "rootVolume": {
        "size": 40,
        "volumetype": "SAS"
      }
    },
    "type": "vm"
  },
  "status": {
    "phase": ""
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
