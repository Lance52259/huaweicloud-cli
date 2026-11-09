# CreateNode

This API is used to create a node in a specified cluster.
> - If there is no cluster, [create one](cce_02_0236.xml).
> - The URL for cluster management is in the format of **https://Endpoint/uri**. In the URL, **uri** indicates the resource path, that is, the path for API access.

- Service: CCE (CCE)
- API Version: v3
- Request: `POST /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/nodes`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml).
  --nodepoolScaleUp
    optional    string    query    **Definition** 
    Whether a node creation request is delivered for node pool scale-out. If the parameter is set to **NodepoolScaleUp**, CCE automatically adjusts the number of nodes to be created based on the CIDR block of the current cluster subnet. If the subnet supports only one user node, but the requested number of nodes exceeds that, CCE will create only one node. If the parameter is not set to **NodepoolScaleUp**, the number of nodes in the corresponding node pool will be automatically updated. 
    **Constraints** 
    N/A 
    **Range** 
    - **NodepoolScaleUp**: Nodes are created for node pool scale-out. 
    
    **Default Value** 
    N/A
  --apiVersion
    required    string    body    **Definition** 
    API version 
    **Constraints** 
    The value cannot be changed. 
    **Range** 
    N/A 
    **Default Value** 
    v3
  --kind
    required    string    body    **Definition** 
    API type 
    **Constraints** 
    The value cannot be changed. 
    **Range** 
    N/A 
    **Default Value** 
    Node
  --spec.az
    required    string    body    Name of the AZ where the node to be created is located, leave it blank or enter "random" to select a random AZ.
    [For details about AZs supported by CCE, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?CCE).](tag:hws)
    [For details about AZs supported by CCE, see [Regions and Endpoints](https://developer.huaweicloud.com/intl/en-us/endpoint?CCE).](tag:hws_hk)
  --spec.flavor
    required    string    body    Node specifications. For details about the node specifications supported by CCE, see [Node Flavor Description](https://support.huaweicloud.com/api-cce/cce_02_0368.html).
  --spec.rootVolume.size
    required    integer    body    **Definition** Disk size, in GiB 
    **Constraints** N/A 
    **Range** 
    - System disk: 40 to 1024 
    [- Value range for data disks: 100 to 32768](tag:sbc,hk_sbc,ctc,cmcc,g42,tm,hk_tm,hk_g42,hcso) 
    [- Value range for the first data disk: 20 to 32768 (When **storage** is not specified, this value range becomes 100 to 32768.)](tag:hws,hws_hk) 
    [- Value range for the first data disk: 100 to 32768](tag:hcs) 
    [- Value range for other data disks: 10 to 32768 (When **storage** is not specified, this value range becomes 100 to 32768.)](tag:hws,hws_hk,hcs) 
    [> For clusters of v1.28 and later, the value range of the system disk size can be 20 to 1024.](tag:hws,hws_hk) 
    
    **Default Value** N/A
  --spec.rootVolume.volumetype
    required    string    body    Disk type. For details about possible values, see the description of the **root_volume** parameter in the API used to create an ECS in the ECS API reference.
    
    - **SAS**: high I/O disk
    - **SSD**: ultra-high I/O disk
    - **SATA**: common I/O disk SATA disks have been removed from EVS. You can find them attached only on existing nodes.
    [- **ESSD2**: Extreme SSD V2 disk](tag:hws)
    [- **GPSSD2**: General Purpose SSD V2 disk](tag:hws)
  --metadata.annotations.{*}
    optional    string    body    **Definition** 
    CCE node annotations, in key-value pairs (not the native Kubernetes annotations). 
    > **annotations** are not used to identify or select objects. The metadata in **annotations** may be small or large, structured or unstructured, and may include characters that are not allowed in labels. 
    
    **Constraints** 
    This parameter is only used for query and cannot be input through a request. Entered data of this parameter is invalid. 
    **Range** 
    Annotations are not used to identify or select objects. The metadata in **annotations** may be small or large, structured or unstructured, and may include characters that are not allowed in labels. 
    **Default Value** 
    N/A 
    
    Example: 
    ``` 
    "annotations": { 
    "key1" : "value1", 
    "key2" : "value2" 
    }
    ```
  --metadata.creationTimestamp
    optional    string    body    **Definition** 
    Time when a node was created 
    **Constraints** 
    The value is automatically generated after the object is created. A user-defined value will not take effect. 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --metadata.labels.{*}
    optional    string    body    **Definition** 
    CCE node label (not the native Kubernetes label). 
    > Labels are used to select objects that meet certain criteria. Each label is a key-value pair. 
    
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A 
    
    Example: 
    ``` 
    "labels": {
    "key" : "value" 
    } 
    ```
  --metadata.name
    optional    string    body    **Definition** 
    Node name. 
    **Constraints** 
    - Enter 1 to 56 characters starting with a lowercase letter and not ending with a hyphen (-). Only lowercase letters, digits, hyphens (-), and periods (.) are allowed. 
    - If **name** is an empty string or is not specified, the node name is generated based on the default rule, which is *cluster-name-random-characters*. If the cluster name is too long, only the first 36 characters are used. 
    - If the number of nodes (**count**) is greater than **1**, some random characters are added to the end of the entered node name according to the default rule, which is *entered-name-random-characters*. If the length of the entered node name exceeds 50 characters, CCE uses the first 50 characters and adds random characters to the end of the node name. 
    
    **Range** 
    Enter 1 to 56 characters starting with a lowercase letter and not ending with a hyphen (-). Only lowercase letters, digits, hyphens (-), and periods (.) are allowed. 
    **Default Value** 
    N/A
  --metadata.ownerReferences.hyperNodeID
    optional    string    body    **Definition** 
    Supernode ID. If a node is not a supernode, this field is not displayed. 
    **Constraints** 
    N/A 
    **Range**
    N/A 
    **Default Value**
    N/A
  --metadata.ownerReferences.hyperNodeName
    optional    string    body    **Definition** 
    Supernode name. If a node is not a supernode, this field is not displayed. 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --metadata.ownerReferences.nodepoolID
    optional    string    body    **Details**: 
    UID of a node pool 
    **Constraints**: 
    The value is automatically generated after the object is created. A user-defined value will not take effect. 
    **Options**: 
    N/A 
    **Default value**: 
    N/A
  --metadata.ownerReferences.nodepoolName
    optional    string    body    **Definition** 
    Node pool name 
    **Constraints** 
    The value is automatically generated after the object is created. A user-defined value will not take effect. 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --metadata.uid
    optional    string    body    **Definition** 
    Node ID, which uniquely identifies a node 
    **Constraints** 
    The value is automatically generated after the object is created. A user-defined value will not take effect. 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --metadata.updateTimestamp
    optional    string    body    **Definition** 
    Time when a node was updated 
    **Constraints** 
    The value is automatically generated after the object is created. A user-defined value will not take effect. 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --spec.billingMode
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
  --spec.count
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
  --spec.dataVolumes.[N].cluster_id
    optional    string    body    ID of the storage pool used by the ECS system disk. This field is used only for DeC clusters, which functions as **dssPoolID**, that is, the ID of the DSS storage pool.
    
    [To obtain the value, see the **ID** field in the [API used to obtain details of a DSS storage pool](https://support.huaweicloud.com/en-us/api-dss/dss_02_1001.html).](tag:hws)
    [To obtain the value, see the **ID** field in the [API used to obtain details of a DSS storage pool](https://support.huaweicloud.com/intl/en-us/api-dss/dss_02_1001.html).](tag:hws_hk)
  --spec.dataVolumes.[N].cluster_type
    optional    string    body    Storage class of the cloud server system disk. The value is always **dss**. This field is used only for DeC clusters.
  --spec.dataVolumes.[N].extendParam.{*}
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
  --spec.dataVolumes.[N].hw:passthrough
    optional    boolean    body    - Pay attention to this field if your ECS is SDI-compliant. If the value of this field is **true**, an SCSI disk will be created.
    - If the node pool type is **ElasticBMS**, this field must be set to **true**.
    - If a node specification involves local disks and EVS disks at the same time, set the disk initialization parameters. For details, see [Attaching Disks to a Node](node_storage_example.xml).
  --spec.dataVolumes.[N].iops
    optional    integer    body    When the disk type is GPSSD2 or ESSD2, parameter iops must be configured.
    > - Pay-per-use
    > - For details, see [Disk Types and Performance](https://support.huaweicloud.com/intl/en-us/productdesc-evs/en-us_topic_0014580744.html).
  --spec.dataVolumes.[N].metadata.__system__cmkid
    optional    string    body    CMK ID, which indicates encryption in **metadata**. This field is used with **__system__encrypted**.
  --spec.dataVolumes.[N].metadata.__system__encrypted
    optional    string    body    Whether the EVS disk is encrypted. The value **0** indicates that the EVS disk is not encrypted, and the value **1** indicates that the EVS disk is encrypted.
    
    If this parameter is not specified, EVS disks will not be encrypted by default.
  --spec.dataVolumes.[N].size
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
  --spec.dataVolumes.[N].throughput
    optional    integer    body    When the disk type is GPSSD2, parameter throughput must be configured.
    > - Pay-per-use
    > - For details, see [Disk Types and Performance](https://support.huaweicloud.com/intl/en-us/productdesc-evs/en-us_topic_0014580744.html).
  --spec.dataVolumes.[N].volumetype
    optional    string    body    Disk type. For details about possible values, see the description of the **root_volume** parameter in the API used to create an ECS in the ECS API reference.
    
    - **SAS**: high I/O disk
    - **SSD**: ultra-high I/O disk
    - **SATA**: common I/O disk SATA disks have been removed from EVS. You can find them attached only on existing nodes.
    [- **ESSD2**: Extreme SSD V2 disk](tag:hws)
    [- **GPSSD2**: General Purpose SSD V2 disk](tag:hws)
  --spec.dedicatedHostId
    optional    string    body    **Definition** 
    ID of the DeH to which nodes will be scheduled 
    **Constraints** 
    This parameter is not supported when you add a node during node pool creation. 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --spec.ecsGroupId
    optional    string    body    **Definition** 
    ECS group ID. If this parameter is specified, nodes will be created in the specific ECS group. 
    **Constraints** 
    This configuration does not take effect during node pool creation or updates. To ensure that all nodes in a node pool are in the same ECS group, configure **nodeManagement** in the node pool. 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --spec.extendParam.DockerLVMConfigOverride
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
  --spec.extendParam.agency_name
    optional    string    body    Specifies the IAM agency name.
    
    An agency is created by a tenant administrator on IAM to provide temporary credentials for CCE nodes to access cloud services.
  --spec.extendParam.alpha.cce/NodeImageID
    optional    string    body    **Definition**:
    Private image ID of a node, which is obtained from the IMS console. This parameter is required when private images are used. 
    **Constraints**:
    N/A
    [> - If the **securityReinforcementType** parameter in **extendParam** is set to **cybersecurity**, security hardening will be enabled for the node. In this case, the node OS must be Huawei Cloud EulerOS 2.0.](tag:hws)
    
    **Range**:
    N/A 
    **Default Value**:
    N/A
  --spec.extendParam.alpha.cce/postInstall
    optional    string    body    Post-installation script.
    > The input value must be Base64-encoded. (Command: echo -n "Content to be encoded" | base64)
  --spec.extendParam.alpha.cce/preInstall
    optional    string    body    Pre-installation script.
    > The input value must be Base64-encoded. (Command: echo -n "Content to be encoded" | base64)
  --spec.extendParam.chargingMode
    optional    integer    body    Billing mode of a node. This parameter has been deprecated. Use the **billingMode** parameter in **NodeSpec**.
  --spec.extendParam.containerBaseSize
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
  --spec.extendParam.dockerBaseSize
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
  --spec.extendParam.ecs:performancetype
    optional    string    body    **Definition** 
    Type of an ECS flavor. This field is returned in the response. 
    **Constraints** 
    N/A 
    **Range**:
    Refer to the description of the **ecs:performancetype** parameter in "Listing Flavor Details and Extended Information" of the ECS API Reference to understand the ECS flavor types.
    [For details, see [Querying Details About Flavors and Extended Flavor Information](https://support.huaweicloud.com/en-us/api-ecs/en-us_topic_0020212656.html)](tag:hws)
    [For details, see [Listing Flavor Details and Extended Information](https://support.huaweicloud.com/intl/en-us/api-ecs/en-us_topic_0020212656.html)](tag:hws_hk)
  --spec.extendParam.init-node-password
    optional    string    body    **Definition** 
    Node password. If this parameter is used only in a response, asterisks (*) are displayed. It is not returned in the responses related to node pools. 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --spec.extendParam.isAutoPay
    optional    string    body    Whether to deduct fees automatically.
    
    - **true**: Enable automatic fee deduction.
    - **false**: Do not enable automatic fee deduction.
    
    > This field is valid when **billingMode** is set to **1** or **2** (discarded). If not specified when **billingMode** is set to **1**, auto fee deduction is not enabled. (Discarded: If not specified when **billingMode** is set to **2**, auto fee deduction is enabled.)
  --spec.extendParam.isAutoRenew
    optional    string    body    Whether auto renewal is enabled.
    - **true**: Auto renewal is enabled.
    - **false**: Auto renewal is not enabled.
    > This field is valid when **billingMode** is set to **1** or **2** (discarded). If not specified, auto renewal is not enabled.
  --spec.extendParam.kubeReservedMem
    optional    integer    body    Reserved memory of nodes, reserved values for kubernetes components.
  --spec.extendParam.marketType
    optional    string    body    **Details**:
    When creating a spot ECS, this parameter should be set to **spot**. 
    **Constraints**: This parameter is valid only when **billingMode** is set to **0**. 
    **Options**: 
    N/A 
    **Default value**:
    N/A
  --spec.extendParam.maxPods
    optional    integer    body    Maximum number of pods that can be created on a node, including the default system pods. Typically, the value ranges from 16 to 256. For nodes using secure runtime v2 (kuasar-vmm), the value ranges from 16 to 1024.
    
    This limit prevents the node from being overloaded of pods.
    
    The number of pods that can be created on a node is determined by multiple parameters. For details, see [Maximum Number of Pods That Can Be Created on a Node](maxPods.xml).
  --spec.extendParam.nicMultiqueue
    optional    string    body    - Number of ENI queues. Example setting:
    
    ```
    "[{\"queue\":4}]"
    ```
    
    The following fields are included:
    - **queue**: number of ENI queues.
    - This field can be configured only for BMS nodes in a CCE Turbo cluster.
    - Supported proportions are {"1":128, "2":92, "4":92, "8":32, "16":16, "28":9}. That is, if there is one queue, a maximum of 128 ENIs can be bound. If there are two queues, a maximum of 92 ENIs can be bound for two queues.
    - A larger number of ENI queues indicates higher performance but fewer ENIs can be bound. The queue settings cannot be changed after the node pool is created.
  --spec.extendParam.nicThreshold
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
  --spec.extendParam.offloadNode
    optional    string    body    Whether the node belongs to a CCE Turbo cluster.
  --spec.extendParam.orderID
    optional    string    body    **Definition** 
    Order ID 
    **Constraints** 
    This parameter is included in the responses only during node creation if the node is billed on a yearly/monthly basis with auto payment enabled. It is not returned in the responses related to node pools. 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --spec.extendParam.periodNum
    optional    integer    body    Subscription duration. The value can be:
    - If **periodType** is **month**, the value ranges from **1** to **9**.
    - If **periodType** is **year**, the value is **1**.
    > This field is valid and mandatory when **billingMode** is set to **1** or **2** (discarded).
  --spec.extendParam.periodType
    optional    string    body    - **month**: The unit is month.
    - **year**: The unit is year.
    > This field is valid and mandatory only when **billingMode** is set to **1** (yearly/monthly billing) or **2** (yearly/monthly billing with auto renewal enabled) (discarded).
  --spec.extendParam.productID
    optional    string    body    **Definition** 
    Product ID 
    **Constraints** 
    This parameter is included in the responses if the node is billed on a yearly/monthly basis with auto payment enabled or the node pool is billed on a yearly/monthly basis. 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --spec.extendParam.publicKey
    optional    string    body    **Definition** 
    Public key of a node, which is used for SSH key login 
    **Constraints** 
    - This parameter is invalid if you use a key pair to log in to the node. 
    - This parameter cannot be configured during node pool creation and updates. 
    
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --spec.extendParam.securityReinforcementType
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
  --spec.extendParam.serverMetadataHttpTokens
    optional    string    body    **Details**:
    Specifies whether the token is optional. The default value is optional.
    **Constraints**:
    N/A
    **Options**:
    - optional：The token is optional.
    - required：The token is required, which means IMDS v1 is disabled and IMDS v2 is enabled.
    
    **Default value**:
    optional
  --spec.extendParam.spotPrice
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
  --spec.extendParam.systemReservedMem
    optional    integer    body    Reserved memory of nodes, reserved values for system components.
  --spec.faultDomain
    optional    string    body    Cloud server failure domain. The node is created in the failure domain specified by this field.
    
    >You must specify the ECS to which the failure domain policy applies and enable the failure domain feature.
  --spec.hostnameConfig.type
    optional    string    body    Configuration type of the Kubernetes node name. The default value is privateIp.
    
    -  privateIp: The Kubernetes node is named after its IP address.
    -  cceNodeName: The Kubernetes node is named after the CCE node.
    
    > - For a node which is configured using cceNodeName, the name is the same as the Kubernetes node name and the ECS name. The node name cannot be changed. If the ECS name is changed on the ECS console, the node name will retain unchanged after ECS synchronization.
    > - For a node which is configured using cceNodeName, to avoid a conflict between Kubernetes nodes, the system automatically adds a suffix to each node name. The suffix is in the format of A hyphen (-) Five random characters. The value of the random characters is a lowercase letter or a digit ranging from 0 to 9.
  --spec.initializedConditions.[N]
    optional    array<string>    body    Custom initialization flag.
    
    Before CCE nodes are initialized, they are tainted with **node.cloudprovider.kubernetes.io/uninitialized** to prevent pods from being scheduled to them.
    
    CCE supports custom initialization flags. After receiving the **initializedConditions** parameter, CCE converts the parameter value into a node label and provisions the label with the node, for example, **cloudprovider.openvessel.io/inject-initialized-conditions=CCEInitial_CustomedInitial**.
    
    After the node is labeled, its **status.Conditions** is polled to check whether the **type** of **conditions** has a flag name, such as **CCEInitial** and **CustomedInitial**. If all input flags exist and their status is **True**, the node initialization is complete and the initialization taint is removed.
    
    - Use only letters and digits. Max. characters: 20.
    - Max. flags: 2.
  --spec.isStatic
    optional    boolean    body    Whether the node is an accepted node.
  --spec.k8sTags.{*}
    optional    string    body    Defined in key-value pairs. A maximum of 20 key-value pairs are allowed.
    - **Key**: Enter 1 to 63 characters, starting with a letter or digit. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed. A DNS subdomain can be prefixed to a key and contain a maximum of 253 characters. Example DNS subdomain: example.com/my-key
    - **Value**: The value can be left blank or contain 1 to 63 characters that start with a letter or digit. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed in the character string.
    When creating a node, you can specify an initial value for this field, and this field is not returned during query. When creating a node pool, you can specify an initial value in the node template, and this field is returned during query. In other scenarios, this field is not returned during query.
    
    
    Example:
    ```
    "k8sTags": {
      "key": "value"
    }
    ```
  --spec.login.removeSSHKey
    optional    boolean    body    **Definition** 
    Whether to remove the key pair login setting of a node pool during the node pool update 
    **Constraints** 
    This parameter is supported only during node pool updates. If it is set to **true**, no SSH key can be specified. 
    **Range** 
    N/A 
    **Default Value** 
    false
  --spec.login.removeUserPassword
    optional    boolean    body    **Definition** 
    Whether to remove the password login setting of a node pool during the node pool update 
    **Constraints** 
    This parameter is supported only during node pool updates. If it is set to **true**, no user password can be specified. 
    **Range** 
    N/A 
    **Default Value** 
    false
  --spec.login.sshKey
    optional    string    body    **Details**:
    Name of the key pair used for login
    **Constraints**:
    None
    **Options**:
    N/A
    **Default value**:
    N/A
  --spec.login.userPassword.password
    optional    string    body    If a username and a password are used to create a node, this field is shielded in the response body.
    A password must meet the following complexity requirements:
    - Contains 8 to 26 characters.
    - Contains at least three of the following character types: uppercase letters, lowercase letters, digits, and special characters (!@$%^-_=+[{}]:,./?~#*)
    - Cannot contain the username or the username spelled backwards.
    The **password** field must be salted during node creation. For details, see [Adding a Salt in the password Field When Creating a Node](add-salt.xml).
  --spec.login.userPassword.username
    optional    string    body    Login account. Defaults to **root**.
  --spec.nodeNameTemplate.nodeNamePrefix
    optional    string    body    **Definition** 
    Node name prefix. If this parameter is left empty or set to the default value, no prefix will be added to the node name. 
    **Constraints** 
    Only lowercase letters, digits, hyphens (-), and periods (.) are allowed. The value must start with a lowercase letter and comply with the DNS subdomain naming rules defined in [RFC 1123](https://tools.ietf.org/html/rfc1123). 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --spec.nodeNameTemplate.nodeNameSuffix
    optional    string    body    **Definition** 
    Node name suffix. If this parameter is left empty or set to the default value, no suffix will be added to the node name. 
    **Constraints** 
    Only lowercase letters, digits, hyphens (-), and periods (.) are allowed. The suffix must end with a lowercase letter or digit and comply with the DNS subdomain naming rules defined in [RFC 1123](https://tools.ietf.org/html/rfc1123). 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --spec.nodeNicSpec.extNics.[N].fixedIps.[N]
    optional    array<string>    body    **Definition** 
    The IP address of a primary network interface is specified using **fixedIps**. The number of IP addresses cannot be greater than the number of created nodes. 
    **Constraints** 
    - Either **fixedIps** or **ipBlock** can be specified. 
    - **fixedIps** cannot be specified for extended network interfaces. 
    - This parameter cannot be configured during node pool creation. 
    - This parameter is not present in the responses related to node pools.
  --spec.nodeNicSpec.extNics.[N].ipBlock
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
  --spec.nodeNicSpec.extNics.[N].subnetId
    optional    string    body    ID of the subnet to which the NIC belongs. If **subnetId** is not specified when creating the primary NIC, the cluster subnet is used. When creating a secondary NIC, you must specify **subnetId**.
  --spec.nodeNicSpec.extNics.[N].subnetList.[N]
    optional    array<string>    body    **Definition**: 
    Network ID list of the subnet where the network interface resides. Multiple subnets can be configured for a node pool. 
    **Constraints**: 
    A maximum of 20 subnets can be configured
  --spec.nodeNicSpec.primaryNic.fixedIps.[N]
    optional    array<string>    body    **Definition** 
    The IP address of a primary network interface is specified using **fixedIps**. The number of IP addresses cannot be greater than the number of created nodes. 
    **Constraints** 
    - Either **fixedIps** or **ipBlock** can be specified. 
    - **fixedIps** cannot be specified for extended network interfaces. 
    - This parameter cannot be configured during node pool creation. 
    - This parameter is not present in the responses related to node pools.
  --spec.nodeNicSpec.primaryNic.ipBlock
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
  --spec.nodeNicSpec.primaryNic.subnetId
    optional    string    body    ID of the subnet to which the NIC belongs. If **subnetId** is not specified when creating the primary NIC, the cluster subnet is used. When creating a secondary NIC, you must specify **subnetId**.
  --spec.nodeNicSpec.primaryNic.subnetList.[N]
    optional    array<string>    body    **Definition**: 
    Network ID list of the subnet where the network interface resides. Multiple subnets can be configured for a node pool. 
    **Constraints**: 
    A maximum of 20 subnets can be configured
  --spec.offloadNode
    optional    boolean    body    Whether the node belongs to a CCE Turbo cluster.
    >This parameter is not supported when you add a node during node pool creation.
  --spec.os
    optional    string    body    guration management parameter **storage** is used and the **name** field of **virtualSpaces** in **StorageGroups** is set to **share**.
    **Details**:
    OS type of a node. For details about the supported OSs, see [Node OSs](node-os.xml).
    **Constraints**:
    - If this parameter is not specified when you create a node, CCE automatically selects an OS version supported by the cluster version.
    - If the selected OS is not supported by the current cluster version, it will be automatically replaced with a supported OS of the same series.
    - If the **alpha.cce/NodeImageID** parameter in **extendParam** is specified during node creation, the node will use private images. In this case, this parameter is optional. 
    [- If the **securityReinforcementType** parameter in **extendParam** is set to **cybersecurity** during node creation, security hardening will be enabled for the node. In this case, the node OS must be Huawei Cloud EulerOS 2.0. If no private image is configured, this parameter must be set to **Huawei Cloud EulerOS 2.0**. If a private image is configured and the private image uses Huawei Cloud EulerOS 2.0, this parameter is optional.](tag:hws) 
    
    **Options**: 
    N/A 
    **Default value**:
    N/A
  --spec.partition
    optional    string    body    **Details**: 
    Zone that a node belongs to. It can be the central cloud[ or an [edge site](https://support.huaweicloud.com/intl/en-us/usermanual-cloudpond/ies_02_0401.html)].(tag:hws_hk) 
    **Constraints**: 
    This field can be specified only for CCE Turbo clusters that support distributed clouds. 
    **Options**: 
      - **center**: central cloud 
      - AZ ID of the edge site 
    
    **Default value**: 
    N/A
  --spec.publicIP.bandwidth.chargemode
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
  --spec.publicIP.bandwidth.sharetype
    optional    string    body    **Details**: 
    Bandwidth sharing type. Dedicated bandwidth is supported only. **PER** specifies dedicated bandwidth. 
    **Constraints**: 
    None 
    **Options**:
    N/A 
    **Default value**: 
    N/A
  --spec.publicIP.bandwidth.size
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
  --spec.publicIP.count
    optional    integer    body    Number of EIPs to be dynamically created.
    > **count** and **eip** must be set at the same time.
  --spec.publicIP.eip.bandwidth.chargemode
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
  --spec.publicIP.eip.bandwidth.sharetype
    optional    string    body    **Details**: 
    Bandwidth sharing type. Dedicated bandwidth is supported only. **PER** specifies dedicated bandwidth. 
    **Constraints**: 
    None 
    **Options**:
    N/A 
    **Default value**: 
    N/A
  --spec.publicIP.eip.bandwidth.size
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
  --spec.publicIP.eip.iptype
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
  --spec.publicIP.ids.[N]
    optional    array<string>    body    IDs of existing EIPs. The quantity cannot be greater than the number of nodes to be created.
    > If **ids** has been set, you do not need to set **count** and **eip**.
  --spec.publicIP.iptype
    optional    string    body    **Definition**: 
    EIP type, specified in publicip.type in the API for assigning an EIP. 
    [For details, see [Applying for an EIP] (https://support.huaweicloud.com/api-eip/eip_api_0001.html).](tag:hws) 
    [For details, see [Applying for an EIP] (https://support.huaweicloud.com/intl/zh-cn/api-eip/eip_api_0001.html).](tag:hws_hk) 
    **Constraints**: 
    N/A
    **Range**: 
    N/A 
    **Default value**:
    N/A
  --spec.rootVolume.cluster_id
    optional    string    body    ID of the storage pool used by the ECS system disk. This field is used only for DeC clusters, which functions as **dssPoolID**, that is, the ID of the DSS storage pool.
    
    [To obtain the value, see the **ID** field in the [API used to obtain details of a DSS storage pool](https://support.huaweicloud.com/en-us/api-dss/dss_02_1001.html).](tag:hws)
    [To obtain the value, see the **ID** field in the [API used to obtain details of a DSS storage pool](https://support.huaweicloud.com/intl/en-us/api-dss/dss_02_1001.html).](tag:hws_hk)
  --spec.rootVolume.cluster_type
    optional    string    body    Storage class of the cloud server system disk. The value is always **dss**. This field is used only for DeC clusters.
  --spec.rootVolume.extendParam.{*}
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
  --spec.rootVolume.hw:passthrough
    optional    boolean    body    - Pay attention to this field if your ECS is SDI-compliant. If the value of this field is **true**, an SCSI disk will be created.
    - If the node pool type is **ElasticBMS**, this field must be set to **true**.
    - If a node specification involves local disks and EVS disks at the same time, set the disk initialization parameters. For details, see [Attaching Disks to a Node](node_storage_example.xml).
  --spec.rootVolume.iops
    optional    integer    body    When the disk type is GPSSD2 or ESSD2, parameter iops must be configured.
    > - Pay-per-use
    > - For details, see [Disk Types and Performance](https://support.huaweicloud.com/intl/en-us/productdesc-evs/en-us_topic_0014580744.html).
  --spec.rootVolume.metadata.__system__cmkid
    optional    string    body    CMK ID, which indicates encryption in **metadata**. This field is used with **__system__encrypted**.
  --spec.rootVolume.metadata.__system__encrypted
    optional    string    body    Whether the EVS disk is encrypted. The value **0** indicates that the EVS disk is not encrypted, and the value **1** indicates that the EVS disk is encrypted.
    
    If this parameter is not specified, EVS disks will not be encrypted by default.
  --spec.rootVolume.throughput
    optional    integer    body    When the disk type is GPSSD2, parameter throughput must be configured.
    > - Pay-per-use
    > - For details, see [Disk Types and Performance](https://support.huaweicloud.com/intl/en-us/productdesc-evs/en-us_topic_0014580744.html).
  --spec.runtime.name
    optional    string    body    Container runtime:
    - Clusters of v1.25 or earlier: **docker**.
    - Clusters of v1.25 or later: Container runtime varies with the OS. For nodes running EulerOS 2.5 or EulerOS 2.8, the default container runtime is **docker**. For nodes running other OSs, the default container runtime is **containerd**.
  --spec.runtime.runtimeClass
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
  --spec.serverEnterpriseProjectID
    optional    string    body    **Details**: 
    Enterprise project ID of a server. CCE does not support features provided by EPS. This field is used only for synchronizing enterprise project IDs of servers. 
    **Constraints**: 
    To create a node or node pool, you can specify an existing enterprise project for it. If this field is left blank, it inherits the enterprise project attributes of the cluster that runs the node or node pool. When updating a node pool, any configuration modifications you made will apply only to new nodes. You need to modify the enterprise projects of existing nodes on the EPS console. 
    **Options**: 
    N/A 
    **Default value**: 
    If no value is specified during the update, this field will not be updated. If this parameter is left blank, the cluster enterprise project is returned.
  --spec.storage.storageGroups.[N].cceManaged
    optional    boolean    body    Storage space for Kubernetes and runtime components. Only one group can be set to **true**. If this parameter is left blank, the default value **false** is used.
  --spec.storage.storageGroups.[N].name
    optional    string    body    Name of a virtual storage group, which must be unique.
  --spec.storage.storageGroups.[N].selectorNames.[N]
    optional    array<string>    body    **Definition**
    Corresponds to **name** in **storageSelectors**. One group can select multiple selectors, but one selector can be selected by only one group.
    **Constraints**
    System components cannot be separately stored in the system disk and data disks. Therefore, when the selector type is set to **system**, only one selector can be selected for a group.
    **Range**
    N/A
    **Default Value**
    N/A
  --spec.storage.storageGroups.[N].virtualSpaces.[N].lvmConfig.lvType
    optional    string    body    LVM write mode. **linear** indicates the linear mode. **striped** indicates the striped mode, in which multiple disks are used to form a strip to improve disk performance.
  --spec.storage.storageGroups.[N].virtualSpaces.[N].lvmConfig.path
    optional    string    body    Path to which the disk is attached. This parameter takes effect only in user configuration. The value is an absolute path. Digits, letters, periods (.), hyphens (-), and underscores (_) are allowed.
  --spec.storage.storageGroups.[N].virtualSpaces.[N].name
    optional    string    body    Name of a virtualSpace.
    - **share**: share space configuration. **lvmConfig** needs to be configured. 
    - **Kubernetes**: Kubernetes space configuration. **lvmConfig** needs to be configured. 
    - **runtime**: runtime space configuration. **runtimeConfig** needs to be configured.
    - **user**: user space configuration. **lvmConfig** needs to be configured.
  --spec.storage.storageGroups.[N].virtualSpaces.[N].runtimeConfig.lvType
    optional    string    body    LVM write mode. **linear** indicates the linear mode. **striped** indicates the striped mode, in which multiple disks are used to form a strip to improve disk performance.
  --spec.storage.storageGroups.[N].virtualSpaces.[N].size
    optional    string    body    **Definition** 
    Size of a virtualSpace. Only integer percentages are supported, for example, 90%. 
    **Constraints** 
    - The total size of all virtualSpaces in the same storage group must be less than or equal to 100%. 
    - The size of a single virtualSpace must be greater than or equal to 1% and less than or equal to 100%. 
    **Range** 
    1% ~ 100% 
    **Default Value** 
    N/A
  --spec.storage.storageSelectors.[N].matchLabels.count
    optional    string    body    Number of disks to be selected. If this parameter is left blank, all disks of this type are selected.
  --spec.storage.storageSelectors.[N].matchLabels.iops
    optional    string    body    Disk iops for GPSSD2 or ESSD2. If this parameter is left unspecified, the disk iops is not limited. Example: 3000.
  --spec.storage.storageSelectors.[N].matchLabels.metadataCmkid
    optional    string    body    Customer master key ID of an encrypted disk. The value is a 36-byte string.
  --spec.storage.storageSelectors.[N].matchLabels.metadataEncrypted
    optional    string    body    Disk encryption identifier. **0** indicates that the disk is not encrypted, and **1** indicates that the disk is encrypted.
  --spec.storage.storageSelectors.[N].matchLabels.size
    optional    string    body    Matched disk size. If this parameter is left unspecified, the disk size is not limited. Example: 100
  --spec.storage.storageSelectors.[N].matchLabels.throughput
    optional    string    body    Disk throughput for GPSSD2. If this parameter is left unspecified, the disk throughput is not limited. Example: 125.
  --spec.storage.storageSelectors.[N].matchLabels.volumeType
    optional    string    body    **Definition** 
    EVS disk type. Supported types include **SSD**, **GPSSD**, **SAS**, **ESSD**, and **SATA**. If this parameter is left empty, there is no restriction on the EVS disk type. 
    **Constraints** 
    N/A 
    **Range** 
    N/A
    **Default Value** 
    N/A
  --spec.storage.storageSelectors.[N].name
    optional    string    body    Selector name, used as the index of **selectorNames** in **storageGroup**. Therefore, the name of each selector must be unique.
  --spec.storage.storageSelectors.[N].storageType
    optional    string    body    Specifies the storage type. Currently, only **evs** (EVS volumes) and **local** (local volumes) are supported. The local storage does not support disk selection. All local disks will form a VG. Therefore, only one storageSelector of the local type is allowed.
  --spec.taints.[N].effect
    optional    string    body    **Definition** 
    Effect of a Kubernetes taint 
    **Constraints** 
    N/A 
    **Range** 
    **NoSchedule**, **PreferNoSchedule**, and **NoExecute** 
    **Default Value** 
    N/A
  --spec.taints.[N].key
    optional    string    body    **Definition** 
    Key of a Kubernetes taint 
    **Constraints** 
    The value must contain 1 to 63 characters starting and ending with a letter or digit. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed. 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --spec.taints.[N].value
    optional    string    body    **Definition** 
    Key of a Kubernetes taint 
    **Constraints** 
    The value must contain 1 to 63 characters starting and ending with a letter or digit. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed. 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --spec.userTags.[N].key
    optional    string    body    Key of the cloud server label. The value cannot start with **CCE-** or **__type_baremetal**.
  --spec.userTags.[N].value
    optional    string    body    Value of the cloud server label.
  --spec.waitPostInstallFinish
    optional    boolean    body    **Definition** 
    Whether pods can be scheduled onto a node before the post-installation script has completed execution during node creation. If this parameter is not specified or is set to **false**, pods can be scheduled to an available node after the Kubernetes node is ready. If this parameter is set to **true**, pods can be scheduled to an available node only after the Kubernetes node is ready and the post-installation script has been executed. 
    
    **Constraints** 
    N/A
    
    **Range** 
    - **false**: Pods can be scheduled to an available node after the Kubernetes node is ready. 
    - **true**: Pods can be scheduled to an available node only after the Kubernetes node is ready and the post-installation script has been executed. 
    
    **Default Value** 
    false
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCE CreateNode/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCE CreateNode/v3 --skeleton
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
      "labels": {
        "{*}": "value"
      },
      "name": "string",
      "ownerReferences": {
        "hyperNodeID": "string",
        "hyperNodeName": "string",
        "nodepoolID": "string",
        "nodepoolName": "string"
      },
      "uid": "string",
      "updateTimestamp": "string"
    },
    "spec": {
      "az": "string",
      "billingMode": 0,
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
        "count": 0,
        "eip": {
          "bandwidth": {
            "chargemode": "string",
            "sharetype": "string",
            "size": 0
          },
          "iptype": "string"
        },
        "ids": [
          {}
        ],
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
      "waitPostInstallFinish": true
    }
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "nodepoolScaleUp": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CCE CreateNode/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  kind
    string    **Definition** 
    API type 
    **Constraints** 
    The value cannot be changed. 
    **Range** 
    N/A 
    **Default Value** 
    Node
  apiVersion
    string    **Definition** 
    API version 
    **Constraints** 
    The value cannot be changed. 
    **Range** 
    N/A 
    **Default Value** 
    v3
  metadata.name
    string    **Definition** 
    Node name. 
    **Constraints** 
    - Enter 1 to 56 characters starting with a lowercase letter and not ending with a hyphen (-). Only lowercase letters, digits, hyphens (-), and periods (.) are allowed. 
    - If **name** is an empty string or is not specified, the node name is generated based on the default rule, which is *cluster-name-random-characters*. If the cluster name is too long, only the first 36 characters are used. 
    - If the number of nodes (**count**) is greater than **1**, some random characters are added to the end of the entered node name according to the default rule, which is *entered-name-random-characters*. If the length of the entered node name exceeds 50 characters, CCE uses the first 50 characters and adds random characters to the end of the node name. 
    
    **Range** 
    Enter 1 to 56 characters starting with a lowercase letter and not ending with a hyphen (-). Only lowercase letters, digits, hyphens (-), and periods (.) are allowed. 
    **Default Value** 
    N/A
  metadata.uid
    string    **Definition** 
    Node ID, which uniquely identifies a node 
    **Constraints** 
    The value is automatically generated after the object is created. A user-defined value will not take effect. 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  metadata.labels.{*}
    string    **Definition** 
    CCE node label (not the native Kubernetes label). 
    > Labels are used to select objects that meet certain criteria. Each label is a key-value pair. 
    
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A 
    
    Example: 
    ``` 
    "labels": {
    "key" : "value" 
    } 
    ```
  metadata.annotations.{*}
    string    **Definition** 
    CCE node annotations, in key-value pairs (not the native Kubernetes annotations). 
    > **annotations** are not used to identify or select objects. The metadata in **annotations** may be small or large, structured or unstructured, and may include characters that are not allowed in labels. 
    
    **Constraints** 
    This parameter is only used for query and cannot be input through a request. Entered data of this parameter is invalid. 
    **Range** 
    Annotations are not used to identify or select objects. The metadata in **annotations** may be small or large, structured or unstructured, and may include characters that are not allowed in labels. 
    **Default Value** 
    N/A 
    
    Example: 
    ``` 
    "annotations": { 
    "key1" : "value1", 
    "key2" : "value2" 
    }
    ```
  metadata.creationTimestamp
    string    **Definition** 
    Time when a node was created 
    **Constraints** 
    The value is automatically generated after the object is created. A user-defined value will not take effect. 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  metadata.updateTimestamp
    string    **Definition** 
    Time when a node was updated 
    **Constraints** 
    The value is automatically generated after the object is created. A user-defined value will not take effect. 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  metadata.ownerReferences.nodepoolName
    string    **Definition** 
    Node pool name 
    **Constraints** 
    The value is automatically generated after the object is created. A user-defined value will not take effect. 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  metadata.ownerReferences.nodepoolID
    string    **Details**: 
    UID of a node pool 
    **Constraints**: 
    The value is automatically generated after the object is created. A user-defined value will not take effect. 
    **Options**: 
    N/A 
    **Default value**: 
    N/A
  metadata.ownerReferences.hyperNodeName
    string    **Definition** 
    Supernode name. If a node is not a supernode, this field is not displayed. 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  metadata.ownerReferences.hyperNodeID
    string    **Definition** 
    Supernode ID. If a node is not a supernode, this field is not displayed. 
    **Constraints** 
    N/A 
    **Range**
    N/A 
    **Default Value**
    N/A
  spec.flavor
    string    Node specifications. For details about the node specifications supported by CCE, see [Node Flavor Description](https://support.huaweicloud.com/api-cce/cce_02_0368.html).
  spec.az
    string    Name of the AZ where the node to be created is located, leave it blank or enter "random" to select a random AZ.
    [For details about AZs supported by CCE, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?CCE).](tag:hws)
    [For details about AZs supported by CCE, see [Regions and Endpoints](https://developer.huaweicloud.com/intl/en-us/endpoint?CCE).](tag:hws_hk)
  spec.os
    string    guration management parameter **storage** is used and the **name** field of **virtualSpaces** in **StorageGroups** is set to **share**.
    **Details**:
    OS type of a node. For details about the supported OSs, see [Node OSs](node-os.xml).
    **Constraints**:
    - If this parameter is not specified when you create a node, CCE automatically selects an OS version supported by the cluster version.
    - If the selected OS is not supported by the current cluster version, it will be automatically replaced with a supported OS of the same series.
    - If the **alpha.cce/NodeImageID** parameter in **extendParam** is specified during node creation, the node will use private images. In this case, this parameter is optional. 
    [- If the **securityReinforcementType** parameter in **extendParam** is set to **cybersecurity** during node creation, security hardening will be enabled for the node. In this case, the node OS must be Huawei Cloud EulerOS 2.0. If no private image is configured, this parameter must be set to **Huawei Cloud EulerOS 2.0**. If a private image is configured and the private image uses Huawei Cloud EulerOS 2.0, this parameter is optional.](tag:hws) 
    
    **Options**: 
    N/A 
    **Default value**:
    N/A
  spec.login.sshKey
    string    **Details**:
    Name of the key pair used for login
    **Constraints**:
    None
    **Options**:
    N/A
    **Default value**:
    N/A
  spec.login.userPassword.username
    string    Login account. Defaults to **root**.
  spec.login.userPassword.password
    string    If a username and a password are used to create a node, this field is shielded in the response body.
    A password must meet the following complexity requirements:
    - Contains 8 to 26 characters.
    - Contains at least three of the following character types: uppercase letters, lowercase letters, digits, and special characters (!@$%^-_=+[{}]:,./?~#*)
    - Cannot contain the username or the username spelled backwards.
    The **password** field must be salted during node creation. For details, see [Adding a Salt in the password Field When Creating a Node](add-salt.xml).
  spec.login.removeUserPassword
    boolean    **Definition** 
    Whether to remove the password login setting of a node pool during the node pool update 
    **Constraints** 
    This parameter is supported only during node pool updates. If it is set to **true**, no user password can be specified. 
    **Range** 
    N/A 
    **Default Value** 
    false
  spec.login.removeSSHKey
    boolean    **Definition** 
    Whether to remove the key pair login setting of a node pool during the node pool update 
    **Constraints** 
    This parameter is supported only during node pool updates. If it is set to **true**, no SSH key can be specified. 
    **Range** 
    N/A 
    **Default Value** 
    false
  spec.rootVolume.size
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
  spec.rootVolume.volumetype
    string    Disk type. For details about possible values, see the description of the **root_volume** parameter in the API used to create an ECS in the ECS API reference.
    
    - **SAS**: high I/O disk
    - **SSD**: ultra-high I/O disk
    - **SATA**: common I/O disk SATA disks have been removed from EVS. You can find them attached only on existing nodes.
    [- **ESSD2**: Extreme SSD V2 disk](tag:hws)
    [- **GPSSD2**: General Purpose SSD V2 disk](tag:hws)
  spec.rootVolume.iops
    integer    When the disk type is GPSSD2 or ESSD2, parameter iops must be configured.
    > - Pay-per-use
    > - For details, see [Disk Types and Performance](https://support.huaweicloud.com/intl/en-us/productdesc-evs/en-us_topic_0014580744.html).
  spec.rootVolume.throughput
    integer    When the disk type is GPSSD2, parameter throughput must be configured.
    > - Pay-per-use
    > - For details, see [Disk Types and Performance](https://support.huaweicloud.com/intl/en-us/productdesc-evs/en-us_topic_0014580744.html).
  spec.rootVolume.extendParam.{*}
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
  spec.rootVolume.cluster_id
    string    ID of the storage pool used by the ECS system disk. This field is used only for DeC clusters, which functions as **dssPoolID**, that is, the ID of the DSS storage pool.
    
    [To obtain the value, see the **ID** field in the [API used to obtain details of a DSS storage pool](https://support.huaweicloud.com/en-us/api-dss/dss_02_1001.html).](tag:hws)
    [To obtain the value, see the **ID** field in the [API used to obtain details of a DSS storage pool](https://support.huaweicloud.com/intl/en-us/api-dss/dss_02_1001.html).](tag:hws_hk)
  spec.rootVolume.cluster_type
    string    Storage class of the cloud server system disk. The value is always **dss**. This field is used only for DeC clusters.
  spec.rootVolume.hw:passthrough
    boolean    - Pay attention to this field if your ECS is SDI-compliant. If the value of this field is **true**, an SCSI disk will be created.
    - If the node pool type is **ElasticBMS**, this field must be set to **true**.
    - If a node specification involves local disks and EVS disks at the same time, set the disk initialization parameters. For details, see [Attaching Disks to a Node](node_storage_example.xml).
  spec.rootVolume.metadata.__system__encrypted
    string    Whether the EVS disk is encrypted. The value **0** indicates that the EVS disk is not encrypted, and the value **1** indicates that the EVS disk is encrypted.
    
    If this parameter is not specified, EVS disks will not be encrypted by default.
  spec.rootVolume.metadata.__system__cmkid
    string    CMK ID, which indicates encryption in **metadata**. This field is used with **__system__encrypted**.
  spec.dataVolumes.[N].size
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
  spec.dataVolumes.[N].volumetype
    string    Disk type. For details about possible values, see the description of the **root_volume** parameter in the API used to create an ECS in the ECS API reference.
    
    - **SAS**: high I/O disk
    - **SSD**: ultra-high I/O disk
    - **SATA**: common I/O disk SATA disks have been removed from EVS. You can find them attached only on existing nodes.
    [- **ESSD2**: Extreme SSD V2 disk](tag:hws)
    [- **GPSSD2**: General Purpose SSD V2 disk](tag:hws)
  spec.dataVolumes.[N].iops
    integer    When the disk type is GPSSD2 or ESSD2, parameter iops must be configured.
    > - Pay-per-use
    > - For details, see [Disk Types and Performance](https://support.huaweicloud.com/intl/en-us/productdesc-evs/en-us_topic_0014580744.html).
  spec.dataVolumes.[N].throughput
    integer    When the disk type is GPSSD2, parameter throughput must be configured.
    > - Pay-per-use
    > - For details, see [Disk Types and Performance](https://support.huaweicloud.com/intl/en-us/productdesc-evs/en-us_topic_0014580744.html).
  spec.dataVolumes.[N].extendParam.{*}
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
  spec.dataVolumes.[N].cluster_id
    string    ID of the storage pool used by the ECS system disk. This field is used only for DeC clusters, which functions as **dssPoolID**, that is, the ID of the DSS storage pool.
    
    [To obtain the value, see the **ID** field in the [API used to obtain details of a DSS storage pool](https://support.huaweicloud.com/en-us/api-dss/dss_02_1001.html).](tag:hws)
    [To obtain the value, see the **ID** field in the [API used to obtain details of a DSS storage pool](https://support.huaweicloud.com/intl/en-us/api-dss/dss_02_1001.html).](tag:hws_hk)
  spec.dataVolumes.[N].cluster_type
    string    Storage class of the cloud server system disk. The value is always **dss**. This field is used only for DeC clusters.
  spec.dataVolumes.[N].hw:passthrough
    boolean    - Pay attention to this field if your ECS is SDI-compliant. If the value of this field is **true**, an SCSI disk will be created.
    - If the node pool type is **ElasticBMS**, this field must be set to **true**.
    - If a node specification involves local disks and EVS disks at the same time, set the disk initialization parameters. For details, see [Attaching Disks to a Node](node_storage_example.xml).
  spec.dataVolumes.[N].metadata.__system__encrypted
    string    Whether the EVS disk is encrypted. The value **0** indicates that the EVS disk is not encrypted, and the value **1** indicates that the EVS disk is encrypted.
    
    If this parameter is not specified, EVS disks will not be encrypted by default.
  spec.dataVolumes.[N].metadata.__system__cmkid
    string    CMK ID, which indicates encryption in **metadata**. This field is used with **__system__encrypted**.
  spec.storage.storageSelectors.[N].name
    string    Selector name, used as the index of **selectorNames** in **storageGroup**. Therefore, the name of each selector must be unique.
  spec.storage.storageSelectors.[N].storageType
    string    Specifies the storage type. Currently, only **evs** (EVS volumes) and **local** (local volumes) are supported. The local storage does not support disk selection. All local disks will form a VG. Therefore, only one storageSelector of the local type is allowed.
  spec.storage.storageSelectors.[N].matchLabels.size
    string    Matched disk size. If this parameter is left unspecified, the disk size is not limited. Example: 100
  spec.storage.storageSelectors.[N].matchLabels.volumeType
    string    **Definition** 
    EVS disk type. Supported types include **SSD**, **GPSSD**, **SAS**, **ESSD**, and **SATA**. If this parameter is left empty, there is no restriction on the EVS disk type. 
    **Constraints** 
    N/A 
    **Range** 
    N/A
    **Default Value** 
    N/A
  spec.storage.storageSelectors.[N].matchLabels.iops
    string    Disk iops for GPSSD2 or ESSD2. If this parameter is left unspecified, the disk iops is not limited. Example: 3000.
  spec.storage.storageSelectors.[N].matchLabels.throughput
    string    Disk throughput for GPSSD2. If this parameter is left unspecified, the disk throughput is not limited. Example: 125.
  spec.storage.storageSelectors.[N].matchLabels.metadataEncrypted
    string    Disk encryption identifier. **0** indicates that the disk is not encrypted, and **1** indicates that the disk is encrypted.
  spec.storage.storageSelectors.[N].matchLabels.metadataCmkid
    string    Customer master key ID of an encrypted disk. The value is a 36-byte string.
  spec.storage.storageSelectors.[N].matchLabels.count
    string    Number of disks to be selected. If this parameter is left blank, all disks of this type are selected.
  spec.storage.storageGroups.[N].name
    string    Name of a virtual storage group, which must be unique.
  spec.storage.storageGroups.[N].cceManaged
    boolean    Storage space for Kubernetes and runtime components. Only one group can be set to **true**. If this parameter is left blank, the default value **false** is used.
  spec.storage.storageGroups.[N].selectorNames.[N]
    array<string>    **Definition**
    Corresponds to **name** in **storageSelectors**. One group can select multiple selectors, but one selector can be selected by only one group.
    **Constraints**
    System components cannot be separately stored in the system disk and data disks. Therefore, when the selector type is set to **system**, only one selector can be selected for a group.
    **Range**
    N/A
    **Default Value**
    N/A
  spec.storage.storageGroups.[N].virtualSpaces.[N].name
    string    Name of a virtualSpace.
    - **share**: share space configuration. **lvmConfig** needs to be configured. 
    - **Kubernetes**: Kubernetes space configuration. **lvmConfig** needs to be configured. 
    - **runtime**: runtime space configuration. **runtimeConfig** needs to be configured.
    - **user**: user space configuration. **lvmConfig** needs to be configured.
  spec.storage.storageGroups.[N].virtualSpaces.[N].size
    string    **Definition** 
    Size of a virtualSpace. Only integer percentages are supported, for example, 90%. 
    **Constraints** 
    - The total size of all virtualSpaces in the same storage group must be less than or equal to 100%. 
    - The size of a single virtualSpace must be greater than or equal to 1% and less than or equal to 100%. 
    **Range** 
    1% ~ 100% 
    **Default Value** 
    N/A
  spec.storage.storageGroups.[N].virtualSpaces.[N].lvmConfig.lvType
    string    LVM write mode. **linear** indicates the linear mode. **striped** indicates the striped mode, in which multiple disks are used to form a strip to improve disk performance.
  spec.storage.storageGroups.[N].virtualSpaces.[N].lvmConfig.path
    string    Path to which the disk is attached. This parameter takes effect only in user configuration. The value is an absolute path. Digits, letters, periods (.), hyphens (-), and underscores (_) are allowed.
  spec.storage.storageGroups.[N].virtualSpaces.[N].runtimeConfig.lvType
    string    LVM write mode. **linear** indicates the linear mode. **striped** indicates the striped mode, in which multiple disks are used to form a strip to improve disk performance.
  spec.publicIP.ids.[N]
    array<string>    IDs of existing EIPs. The quantity cannot be greater than the number of nodes to be created.
    > If **ids** has been set, you do not need to set **count** and **eip**.
  spec.publicIP.count
    integer    Number of EIPs to be dynamically created.
    > **count** and **eip** must be set at the same time.
  spec.publicIP.eip.iptype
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
  spec.publicIP.eip.bandwidth.chargemode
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
  spec.publicIP.eip.bandwidth.size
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
  spec.publicIP.eip.bandwidth.sharetype
    string    **Details**: 
    Bandwidth sharing type. Dedicated bandwidth is supported only. **PER** specifies dedicated bandwidth. 
    **Constraints**: 
    None 
    **Options**:
    N/A 
    **Default value**: 
    N/A
  spec.publicIP.iptype
    string    **Definition**: 
    EIP type, specified in publicip.type in the API for assigning an EIP. 
    [For details, see [Applying for an EIP] (https://support.huaweicloud.com/api-eip/eip_api_0001.html).](tag:hws) 
    [For details, see [Applying for an EIP] (https://support.huaweicloud.com/intl/zh-cn/api-eip/eip_api_0001.html).](tag:hws_hk) 
    **Constraints**: 
    N/A
    **Range**: 
    N/A 
    **Default value**:
    N/A
  spec.publicIP.bandwidth.chargemode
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
  spec.publicIP.bandwidth.size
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
  spec.publicIP.bandwidth.sharetype
    string    **Details**: 
    Bandwidth sharing type. Dedicated bandwidth is supported only. **PER** specifies dedicated bandwidth. 
    **Constraints**: 
    None 
    **Options**:
    N/A 
    **Default value**: 
    N/A
  spec.nodeNicSpec.primaryNic.subnetId
    string    ID of the subnet to which the NIC belongs. If **subnetId** is not specified when creating the primary NIC, the cluster subnet is used. When creating a secondary NIC, you must specify **subnetId**.
  spec.nodeNicSpec.primaryNic.fixedIps.[N]
    array<string>    **Definition** 
    The IP address of a primary network interface is specified using **fixedIps**. The number of IP addresses cannot be greater than the number of created nodes. 
    **Constraints** 
    - Either **fixedIps** or **ipBlock** can be specified. 
    - **fixedIps** cannot be specified for extended network interfaces. 
    - This parameter cannot be configured during node pool creation. 
    - This parameter is not present in the responses related to node pools.
  spec.nodeNicSpec.primaryNic.ipBlock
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
  spec.nodeNicSpec.primaryNic.subnetList.[N]
    array<string>    **Definition**: 
    Network ID list of the subnet where the network interface resides. Multiple subnets can be configured for a node pool. 
    **Constraints**: 
    A maximum of 20 subnets can be configured
  spec.nodeNicSpec.extNics.[N].subnetId
    string    ID of the subnet to which the NIC belongs. If **subnetId** is not specified when creating the primary NIC, the cluster subnet is used. When creating a secondary NIC, you must specify **subnetId**.
  spec.nodeNicSpec.extNics.[N].fixedIps.[N]
    array<string>    **Definition** 
    The IP address of a primary network interface is specified using **fixedIps**. The number of IP addresses cannot be greater than the number of created nodes. 
    **Constraints** 
    - Either **fixedIps** or **ipBlock** can be specified. 
    - **fixedIps** cannot be specified for extended network interfaces. 
    - This parameter cannot be configured during node pool creation. 
    - This parameter is not present in the responses related to node pools.
  spec.nodeNicSpec.extNics.[N].ipBlock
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
  spec.nodeNicSpec.extNics.[N].subnetList.[N]
    array<string>    **Definition**: 
    Network ID list of the subnet where the network interface resides. Multiple subnets can be configured for a node pool. 
    **Constraints**: 
    A maximum of 20 subnets can be configured
  spec.count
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
  spec.billingMode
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
  spec.taints.[N].key
    string    **Definition** 
    Key of a Kubernetes taint 
    **Constraints** 
    The value must contain 1 to 63 characters starting and ending with a letter or digit. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed. 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  spec.taints.[N].value
    string    **Definition** 
    Key of a Kubernetes taint 
    **Constraints** 
    The value must contain 1 to 63 characters starting and ending with a letter or digit. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed. 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  spec.taints.[N].effect
    string    **Definition** 
    Effect of a Kubernetes taint 
    **Constraints** 
    N/A 
    **Range** 
    **NoSchedule**, **PreferNoSchedule**, and **NoExecute** 
    **Default Value** 
    N/A
  spec.waitPostInstallFinish
    boolean    **Definition** 
    Whether pods can be scheduled onto a node before the post-installation script has completed execution during node creation. If this parameter is not specified or is set to **false**, pods can be scheduled to an available node after the Kubernetes node is ready. If this parameter is set to **true**, pods can be scheduled to an available node only after the Kubernetes node is ready and the post-installation script has been executed. 
    
    **Constraints** 
    N/A
    
    **Range** 
    - **false**: Pods can be scheduled to an available node after the Kubernetes node is ready. 
    - **true**: Pods can be scheduled to an available node only after the Kubernetes node is ready and the post-installation script has been executed. 
    
    **Default Value** 
    false
  spec.k8sTags.{*}
    string    Defined in key-value pairs. A maximum of 20 key-value pairs are allowed.
    - **Key**: Enter 1 to 63 characters, starting with a letter or digit. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed. A DNS subdomain can be prefixed to a key and contain a maximum of 253 characters. Example DNS subdomain: example.com/my-key
    - **Value**: The value can be left blank or contain 1 to 63 characters that start with a letter or digit. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed in the character string.
    When creating a node, you can specify an initial value for this field, and this field is not returned during query. When creating a node pool, you can specify an initial value in the node template, and this field is returned during query. In other scenarios, this field is not returned during query.
    
    
    Example:
    ```
    "k8sTags": {
      "key": "value"
    }
    ```
  spec.ecsGroupId
    string    **Definition** 
    ECS group ID. If this parameter is specified, nodes will be created in the specific ECS group. 
    **Constraints** 
    This configuration does not take effect during node pool creation or updates. To ensure that all nodes in a node pool are in the same ECS group, configure **nodeManagement** in the node pool. 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  spec.faultDomain
    string    Cloud server failure domain. The node is created in the failure domain specified by this field.
    
    >You must specify the ECS to which the failure domain policy applies and enable the failure domain feature.
  spec.dedicatedHostId
    string    **Definition** 
    ID of the DeH to which nodes will be scheduled 
    **Constraints** 
    This parameter is not supported when you add a node during node pool creation. 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  spec.offloadNode
    boolean    Whether the node belongs to a CCE Turbo cluster.
    >This parameter is not supported when you add a node during node pool creation.
  spec.isStatic
    boolean    Whether the node is an accepted node.
  spec.userTags.[N].key
    string    Key of the cloud server label. The value cannot start with **CCE-** or **__type_baremetal**.
  spec.userTags.[N].value
    string    Value of the cloud server label.
  spec.runtime.name
    string    Container runtime:
    - Clusters of v1.25 or earlier: **docker**.
    - Clusters of v1.25 or later: Container runtime varies with the OS. For nodes running EulerOS 2.5 or EulerOS 2.8, the default container runtime is **docker**. For nodes running other OSs, the default container runtime is **containerd**.
  spec.runtime.runtimeClass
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
  spec.initializedConditions.[N]
    array<string>    Custom initialization flag.
    
    Before CCE nodes are initialized, they are tainted with **node.cloudprovider.kubernetes.io/uninitialized** to prevent pods from being scheduled to them.
    
    CCE supports custom initialization flags. After receiving the **initializedConditions** parameter, CCE converts the parameter value into a node label and provisions the label with the node, for example, **cloudprovider.openvessel.io/inject-initialized-conditions=CCEInitial_CustomedInitial**.
    
    After the node is labeled, its **status.Conditions** is polled to check whether the **type** of **conditions** has a flag name, such as **CCEInitial** and **CustomedInitial**. If all input flags exist and their status is **True**, the node initialization is complete and the initialization taint is removed.
    
    - Use only letters and digits. Max. characters: 20.
    - Max. flags: 2.
  spec.extendParam.ecs:performancetype
    string    **Definition** 
    Type of an ECS flavor. This field is returned in the response. 
    **Constraints** 
    N/A 
    **Range**:
    Refer to the description of the **ecs:performancetype** parameter in "Listing Flavor Details and Extended Information" of the ECS API Reference to understand the ECS flavor types.
    [For details, see [Querying Details About Flavors and Extended Flavor Information](https://support.huaweicloud.com/en-us/api-ecs/en-us_topic_0020212656.html)](tag:hws)
    [For details, see [Listing Flavor Details and Extended Information](https://support.huaweicloud.com/intl/en-us/api-ecs/en-us_topic_0020212656.html)](tag:hws_hk)
  spec.extendParam.orderID
    string    **Definition** 
    Order ID 
    **Constraints** 
    This parameter is included in the responses only during node creation if the node is billed on a yearly/monthly basis with auto payment enabled. It is not returned in the responses related to node pools. 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  spec.extendParam.productID
    string    **Definition** 
    Product ID 
    **Constraints** 
    This parameter is included in the responses if the node is billed on a yearly/monthly basis with auto payment enabled or the node pool is billed on a yearly/monthly basis. 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  spec.extendParam.maxPods
    integer    Maximum number of pods that can be created on a node, including the default system pods. Typically, the value ranges from 16 to 256. For nodes using secure runtime v2 (kuasar-vmm), the value ranges from 16 to 1024.
    
    This limit prevents the node from being overloaded of pods.
    
    The number of pods that can be created on a node is determined by multiple parameters. For details, see [Maximum Number of Pods That Can Be Created on a Node](maxPods.xml).
  spec.extendParam.periodType
    string    - **month**: The unit is month.
    - **year**: The unit is year.
    > This field is valid and mandatory only when **billingMode** is set to **1** (yearly/monthly billing) or **2** (yearly/monthly billing with auto renewal enabled) (discarded).
  spec.extendParam.periodNum
    integer    Subscription duration. The value can be:
    - If **periodType** is **month**, the value ranges from **1** to **9**.
    - If **periodType** is **year**, the value is **1**.
    > This field is valid and mandatory when **billingMode** is set to **1** or **2** (discarded).
  spec.extendParam.isAutoRenew
    string    Whether auto renewal is enabled.
    - **true**: Auto renewal is enabled.
    - **false**: Auto renewal is not enabled.
    > This field is valid when **billingMode** is set to **1** or **2** (discarded). If not specified, auto renewal is not enabled.
  spec.extendParam.isAutoPay
    string    Whether to deduct fees automatically.
    
    - **true**: Enable automatic fee deduction.
    - **false**: Do not enable automatic fee deduction.
    
    > This field is valid when **billingMode** is set to **1** or **2** (discarded). If not specified when **billingMode** is set to **1**, auto fee deduction is not enabled. (Discarded: If not specified when **billingMode** is set to **2**, auto fee deduction is enabled.)
  spec.extendParam.DockerLVMConfigOverride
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
  spec.extendParam.dockerBaseSize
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
  spec.extendParam.containerBaseSize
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
  spec.extendParam.offloadNode
    string    Whether the node belongs to a CCE Turbo cluster.
  spec.extendParam.publicKey
    string    **Definition** 
    Public key of a node, which is used for SSH key login 
    **Constraints** 
    - This parameter is invalid if you use a key pair to log in to the node. 
    - This parameter cannot be configured during node pool creation and updates. 
    
    **Range** 
    N/A 
    **Default Value** 
    N/A
  spec.extendParam.alpha.cce/preInstall
    string    Pre-installation script.
    > The input value must be Base64-encoded. (Command: echo -n "Content to be encoded" | base64)
  spec.extendParam.alpha.cce/postInstall
    string    Post-installation script.
    > The input value must be Base64-encoded. (Command: echo -n "Content to be encoded" | base64)
  spec.extendParam.alpha.cce/NodeImageID
    string    **Definition**:
    Private image ID of a node, which is obtained from the IMS console. This parameter is required when private images are used. 
    **Constraints**:
    N/A
    [> - If the **securityReinforcementType** parameter in **extendParam** is set to **cybersecurity**, security hardening will be enabled for the node. In this case, the node OS must be Huawei Cloud EulerOS 2.0.](tag:hws)
    
    **Range**:
    N/A 
    **Default Value**:
    N/A
  spec.extendParam.nicMultiqueue
    string    - Number of ENI queues. Example setting:
    
    ```
    "[{\"queue\":4}]"
    ```
    
    The following fields are included:
    - **queue**: number of ENI queues.
    - This field can be configured only for BMS nodes in a CCE Turbo cluster.
    - Supported proportions are {"1":128, "2":92, "4":92, "8":32, "16":16, "28":9}. That is, if there is one queue, a maximum of 128 ENIs can be bound. If there are two queues, a maximum of 92 ENIs can be bound for two queues.
    - A larger number of ENI queues indicates higher performance but fewer ENIs can be bound. The queue settings cannot be changed after the node pool is created.
  spec.extendParam.nicThreshold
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
  spec.extendParam.chargingMode
    integer    Billing mode of a node. This parameter has been deprecated. Use the **billingMode** parameter in **NodeSpec**.
  spec.extendParam.marketType
    string    **Details**:
    When creating a spot ECS, this parameter should be set to **spot**. 
    **Constraints**: This parameter is valid only when **billingMode** is set to **0**. 
    **Options**: 
    N/A 
    **Default value**:
    N/A
  spec.extendParam.spotPrice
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
  spec.extendParam.agency_name
    string    Specifies the IAM agency name.
    
    An agency is created by a tenant administrator on IAM to provide temporary credentials for CCE nodes to access cloud services.
  spec.extendParam.kubeReservedMem
    integer    Reserved memory of nodes, reserved values for kubernetes components.
  spec.extendParam.systemReservedMem
    integer    Reserved memory of nodes, reserved values for system components.
  spec.extendParam.init-node-password
    string    **Definition** 
    Node password. If this parameter is used only in a response, asterisks (*) are displayed. It is not returned in the responses related to node pools. 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  spec.extendParam.securityReinforcementType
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
  spec.extendParam.serverMetadataHttpTokens
    string    **Details**:
    Specifies whether the token is optional. The default value is optional.
    **Constraints**:
    N/A
    **Options**:
    - optional：The token is optional.
    - required：The token is required, which means IMDS v1 is disabled and IMDS v2 is enabled.
    
    **Default value**:
    optional
  spec.hostnameConfig.type
    string    Configuration type of the Kubernetes node name. The default value is privateIp.
    
    -  privateIp: The Kubernetes node is named after its IP address.
    -  cceNodeName: The Kubernetes node is named after the CCE node.
    
    > - For a node which is configured using cceNodeName, the name is the same as the Kubernetes node name and the ECS name. The node name cannot be changed. If the ECS name is changed on the ECS console, the node name will retain unchanged after ECS synchronization.
    > - For a node which is configured using cceNodeName, to avoid a conflict between Kubernetes nodes, the system automatically adds a suffix to each node name. The suffix is in the format of A hyphen (-) Five random characters. The value of the random characters is a lowercase letter or a digit ranging from 0 to 9.
  spec.serverEnterpriseProjectID
    string    **Details**: 
    Enterprise project ID of a server. CCE does not support features provided by EPS. This field is used only for synchronizing enterprise project IDs of servers. 
    **Constraints**: 
    To create a node or node pool, you can specify an existing enterprise project for it. If this field is left blank, it inherits the enterprise project attributes of the cluster that runs the node or node pool. When updating a node pool, any configuration modifications you made will apply only to new nodes. You need to modify the enterprise projects of existing nodes on the EPS console. 
    **Options**: 
    N/A 
    **Default value**: 
    If no value is specified during the update, this field will not be updated. If this parameter is left blank, the cluster enterprise project is returned.
  spec.partition
    string    **Details**: 
    Zone that a node belongs to. It can be the central cloud[ or an [edge site](https://support.huaweicloud.com/intl/en-us/usermanual-cloudpond/ies_02_0401.html)].(tag:hws_hk) 
    **Constraints**: 
    This field can be specified only for CCE Turbo clusters that support distributed clouds. 
    **Options**: 
      - **center**: central cloud 
      - AZ ID of the edge site 
    
    **Default value**: 
    N/A
  spec.nodeNameTemplate.nodeNamePrefix
    string    **Definition** 
    Node name prefix. If this parameter is left empty or set to the default value, no prefix will be added to the node name. 
    **Constraints** 
    Only lowercase letters, digits, hyphens (-), and periods (.) are allowed. The value must start with a lowercase letter and comply with the DNS subdomain naming rules defined in [RFC 1123](https://tools.ietf.org/html/rfc1123). 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  spec.nodeNameTemplate.nodeNameSuffix
    string    **Definition** 
    Node name suffix. If this parameter is left empty or set to the default value, no suffix will be added to the node name. 
    **Constraints** 
    Only lowercase letters, digits, hyphens (-), and periods (.) are allowed. The suffix must end with a lowercase letter or digit and comply with the DNS subdomain naming rules defined in [RFC 1123](https://tools.ietf.org/html/rfc1123). 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  status.phase
    string    **Definition** 
    Node status: node resource lifecycle management (such as installation and uninstallation) status and Kubernetes node status in a cluster. 
    **Constraints** 
    This parameter is not present in the response of the API for creating a node. 
    **Range** 
    Node resource lifecycle management (such as installation and uninstallation) status and Kubernetes node status in a cluster. 
    - **Build**: The node is being created. 
    - **Installing**: The node is being managed. 
    - **Upgrading**: The node is being upgraded. 
    - **Active**: The node is running normally. 
    - **Abnormal**: The node is abnormal. 
    - **Deleting**: The node is being deleted. 
    - **Error**: The node is faulty. 
    - **Repairing**: The node is being repaired. This status is generated only when the node restart self-healing policy is enabled for the node pool to which the node belongs. It is not generated when the basic self-healing policy is used. 
    - **RepairFailed**: The node fails to be repaired. This status is generated only when the node restart self-healing policy is enabled for the node pool to which the node belongs. It is not generated when the basic self-healing policy is used.
    
    **Default Value** 
    N/A
  status.lastProbeTime
    string    **Definition** 
    Last time when the node status was checked. If the cluster is in the abnormal, frozen, or intermediate state (for example, creating), the node status check may be affected. If checking a node's status takes longer than 5 minutes, the result is considered meaningless. 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  status.jobID
    string    **Definition** 
    Job ID during creation or deletion. 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  status.serverId
    string    **Definition** 
    ID of the ECS or BMS. 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  status.privateIP
    string    **Definition** 
    Private IP address of the primary network interface on a node. 
    **Constraints** 
    N/A
    **Range** 
    N/A 
    **Default Value** 
    N/A
  status.privateIPv6IP
    string    **Definition** 
    Private IPv6 address of the primary network interface on a node. 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  status.publicIP
    string    **Definition** 
    Node EIP. If the ECS data is not synchronized in real time, you can synchronize the node data through the console. 
    **Constraints** 
    N/A 
    **Range**
    N/A 
    **Default Value** 
    N/A
  status.deleteStatus.previous_total
    integer    **Definition** 
    Total number of existing cluster resource records when the cluster is deleted. 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  status.deleteStatus.current_total
    integer    **Definition** 
    Latest number of resource records, which is generated based on the current cluster resource records. 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  status.deleteStatus.updated
    integer    **Definition** 
    Total number of resource records updated when the cluster is deleted. 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  status.deleteStatus.added
    integer    **Definition** 
    Total number of resource records updated when the cluster is deleted. 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  status.deleteStatus.deleted
    integer    **Definition** 
    Total number of resource records deleted when the cluster is deleted. 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  status.configurationUpToDate
    boolean    **Definition** 
    Whether the node configuration is consistent with the latest configuration of the node template in the node pool that the node belongs to. When a node pool's OS or runtime is updated, the existing nodes may have a different OS or runtime. This means the value of **configurationUpToDate** is **false**. However, resetting the nodes will synchronize their OSs and runtimes with the node pool. This means the value of **configurationUpToDate** is **true**. 
    **Constraints** 
    This parameter is not present in the response of the API for creating or updating a node. 
    **Range**
    N/A 
    **Default Value** 
    N/A
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "apiVersion": "v3",
  "kind": "Node",
  "metadata": {
    "annotations": {
      "jobid": "5ec1518c-87db-11ec-b5e5-0255ac101514",
      "resourceJobId": "5ed0d692-87db-11ec-b5e5-0255ac101514"
    },
    "name": "test-83790",
    "uid": "5ecfddfe-87db-11ec-b5e5-0255ac101514"
  },
  "spec": {
    "az": "******",
    "billingMode": 0,
    "count": 1,
    "dataVolumes": [
      {
        "size": 100,
        "volumetype": "SAS"
      }
    ],
    "extendParam": {
      "chargingMode": 0,
      "ecs:performancetype": "computingv3",
      "init-node-password": "******",
      "maxPods": 110,
      "publicKey": ""
    },
    "flavor": "c7.large.2",
    "login": {
      "sshKey": "KeyPair-001"
    },
    "nodeNicSpec": {
      "primaryNic": {
        "subnetId": "ca964acf-8468-4735-8229-97940ef6c881"
      }
    },
    "os": "EulerOS 2.5",
    "publicIP": {
      "eip": {
        "bandwidth": {}
      }
    },
    "rootVolume": {
      "size": 50,
      "volumetype": "SAS"
    },
    "runtime": {
      "name": "docker"
    },
    "storage": {
      "storageGroups": [
        {
          "cceManaged": true,
          "name": "vgpaas",
          "selectorNames": [
            "cceUse"
          ],
          "virtualSpaces": [
            {
              "name": "runtime",
              "size": "90%"
            },
            {
              "name": "kubernetes",
              "size": "10%"
            }
          ]
        }
      ],
      "storageSelectors": [
        {
          "matchLabels": {
            "count": "1",
            "size": "100",
            "volumeType": "SAS"
          },
          "name": "cceUse",
          "storageType": "evs"
        }
      ]
    }
  },
  "status": {
    "jobID": "5ec1518c-87db-11ec-b5e5-0255ac101514"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
