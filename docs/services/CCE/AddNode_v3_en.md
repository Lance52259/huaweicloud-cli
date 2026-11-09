# AddNode

This API is used to accept a node into a specified cluster.
>The URL for cluster management is in the format of https://Endpoint/uri. In the URL, **uri** indicates the resource path, that is, the path for API access.

- Service: CCE (CCE)
- API Version: v3
- Request: `POST /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/nodes/add`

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
    required    string    body    **Definition** 
    API version 
    **Constraints** 
    The value is fixed and cannot be changed. 
    **Range** 
    N/A 
    **Default Value** 
    v3
  --kind
    required    string    body    **Definition** 
    API type 
    **Constraints** 
    The value is fixed and cannot be changed. 
    **Range** 
    N/A 
    **Default Value** 
    List
  --nodeList.[N].serverID
    required    string    body    **Definition** 
    Server ID, which can be obtained from the ECS or BMS console. 
    > To obtain the server ID, log in to the management console, choose **Service List** > **Compute** > **Elastic Cloud Server** or **Bare Metal Server**, click the server name, and copy the server ID on the server details page. 
    
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --nodeList.[N].spec.os
    required    string    body    **Definition** 
    OS. If you specify a private image, the actual OS version of the IMS image is used. Select an OS version supported by the current cluster[, for example, Huawei Cloud EulerOS 2.0, Ubuntu 22.04, EulerOS 2.9, CentOS 7.6, and EulerOS 2.8](tag:hws,hws_hk). 
    **Constraints** 
    N/A
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --nodeList.[N].spec.extendParam.alpha.cce/NodeImageID
    optional    string    body    **Definition** 
    (Deprecated) ID of the user image to run the target OS. 
    Specifying this parameter is equivalent to specifying **imageID** in **ReinstallVolumeSpec**. The original value will be overwritten. 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --nodeList.[N].spec.hostnameConfig.type
    optional    string    body    Configuration type of the Kubernetes node name. The default value is privateIp.
    
    -  privateIp: The Kubernetes node is named after its IP address.
    -  cceNodeName: The Kubernetes node is named after the CCE node.
    
    > - For a node which is configured using cceNodeName, the name is the same as the Kubernetes node name and the ECS name. The node name cannot be changed. If the ECS name is changed on the ECS console, the node name will retain unchanged after ECS synchronization.
    > - For a node which is configured using cceNodeName, to avoid a conflict between Kubernetes nodes, the system automatically adds a suffix to each node name. The suffix is in the format of A hyphen (-) Five random characters. The value of the random characters is a lowercase letter or a digit ranging from 0 to 9.
  --nodeList.[N].spec.initializedConditions.[N]
    optional    array<string>    body    **Definition** 
    Custom initialization flag, which is left empty by default. 
    
    Before CCE nodes are initialized, **node.cloudprovider.kubernetes.io/uninitialized** is added to the nodes to prevent pods from being scheduled to these nodes. When managing or resetting a node, you can configure the **initializedConditions** parameter to control the taint removal time. By default, the timeout period is not configured. 
    
    Example: 
    1. To manage or reset a node, add **"initializedConditions": ["CCEInitial", "CustomedInitial"]**. 
    2. After custom initialization is complete, CCE will call a Kubernetes API (for example, **PATCH /v1/nodes/{node_ip}/status**) to update the node **conditions** and add two flags whose **type** values are **CCEInitial** and **CustomedInitial**, respectively, and both **status** values are **True**. 
    3. CCE polls **status.Conditions** of nodes to check whether there are **conditions** whose **type** is **CCEInitial** or **CustomedInitial**. If such conditions exist and their statuses are **True**, the node initialization is complete and the initialization taint will be removed. 
    4. **initializedConditions** allows you to configure a timeout interval during node creation. For example, **"initializedConditions": ["CCEInitial:15m", "CustomedInitial:15m"]** indicates that the timeout interval is 15 minutes. After the timeout interval is reached, the initialization conditions will be automatically ignored and the initialization taint will be removed when CCE polls the node. 
    
    The following is an example of **conditions** settings: 
    ``` 
    status: 
      conditions: 
      - type: CCEInitial 
        status: 'True' 
      - type: CustomedInitial 
        status: 'True' 
    ``` 
    
    **Constraints** 
    - The timeout interval in **initializedConditions** ranges from 1 to 99 in the unit of seconds. 
    - Each value must be between 1 and 20 characters long and can only contain letters and digits. 
    - The maximum number of flags cannot exceed 2. 
    - The unit of the timeout interval is minute (m).
  --nodeList.[N].spec.k8sOptions.labels.{*}
    optional    string    body    **Definition** 
    Defined in key-value pairs. 
    - **Key**: The key must contain 1 to 63 characters that start with a letter or digit. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed. A DNS subdomain can be prefixed to a key, for example, **example.com/my-key**, and contain a maximum of 253 characters. 
    - **Value**: The value can be left empty or contain 1 to 63 characters that start and end with a letter or digit. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed. 
    
    Example: 
    ``` 
    "k8sTags": { "key": "value" } 
    ``` 
    
    **Constraints** 
    A maximum of 20 key-value pairs is allowed.
  --nodeList.[N].spec.k8sOptions.maxPods
    optional    integer    body    **Definition** 
    Maximum number of pods that can be created on a node, including the default pods. This parameter is used to prevent the node from being overloaded due to excessive pods. Set this parameter based on your service requirements. 
    **Constraints** 
    N/A 
    **Range** 
    Typically, the value ranges from 16 to 256. For nodes using secure runtime v2 (kuasar-vmm), the value ranges from 16 to 1024.
    **Default Value** 
    N/A
  --nodeList.[N].spec.k8sOptions.nicMultiqueue
    optional    string    body    - Number of ENI queues. Example setting:
    ```
    "[{\"queue\":4}]"
    ```
    The following fields are included:
    - **queue**: number of ENI queues.
    - This field can be configured only for BMS nodes in a CCE Turbo cluster.
    - Supported proportions are {"1":128, "2":92, "4":92, "8":32, "16":16, "28":9}. That is, if there is one queue, a maximum of 128 ENIs can be bound. If there are two queues, a maximum of 92 ENIs can be bound for two queues.
    - A larger number of ENI queues indicates higher performance but fewer ENIs can be bound. The queue settings cannot be changed after the node pool is created.
  --nodeList.[N].spec.k8sOptions.nicThreshold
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
  --nodeList.[N].spec.k8sOptions.taints.[N].effect
    optional    string    body    **Definition** 
    Effect of a Kubernetes taint 
    **Constraints** 
    N/A 
    **Range** 
    **NoSchedule**, **PreferNoSchedule**, and **NoExecute** 
    **Default Value** 
    N/A
  --nodeList.[N].spec.k8sOptions.taints.[N].key
    optional    string    body    **Definition** 
    Key of a Kubernetes taint 
    **Constraints** 
    The value must contain 1 to 63 characters starting and ending with a letter or digit. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed. 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --nodeList.[N].spec.k8sOptions.taints.[N].value
    optional    string    body    **Definition** 
    Key of a Kubernetes taint 
    **Constraints** 
    The value must contain 1 to 63 characters starting and ending with a letter or digit. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed. 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --nodeList.[N].spec.lifecycle.postInstall
    optional    string    body    **Definition** 
    Post-installation script. 
    **Constraints** 
    The characters of both the pre-installation and post-installation scripts are centrally calculated, and the total number of characters after transcoding cannot exceed 10,240. The input value must be encoded using Base64. The method is as follows: 
    ``` 
    echo -n "**" | base64 
    ``` 
    
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --nodeList.[N].spec.lifecycle.preInstall
    optional    string    body    **Definition** 
    Pre-installation script. 
    **Constraints** 
    The characters of both the pre-installation and post-installation scripts are centrally calculated, and the total number of characters after transcoding cannot exceed 10,240. The input value must be encoded using Base64. The method is as follows: 
    ``` 
    echo -n "**" | base64 
    ``` 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --nodeList.[N].spec.lifecycle.waitPostInstallFinish
    optional    boolean    body    **Definition** 
    Whether pods can be scheduled onto a node before the post-installation script has completed execution during node creation. If this parameter is not specified or is set to **false**, pods can be scheduled to an available node after the Kubernetes node is ready. If this parameter is set to **true**, pods can be scheduled to an available node only after the Kubernetes node is ready and the post-installation script has been executed. 
    
    **Constraints** 
    N/A
    
    **Range** 
    - **false**: Pods can be scheduled to an available node after the Kubernetes node is ready. 
    - **true**: Pods can be scheduled to an available node only after the Kubernetes node is ready and the post-installation script has been executed. 
    
    **Default Value** 
    false
  --nodeList.[N].spec.login.removeSSHKey
    optional    boolean    body    **Definition** 
    Whether to remove the key pair login setting of a node pool during the node pool update 
    **Constraints** 
    This parameter is supported only during node pool updates. If it is set to **true**, no SSH key can be specified. 
    **Range** 
    N/A 
    **Default Value** 
    false
  --nodeList.[N].spec.login.removeUserPassword
    optional    boolean    body    **Definition** 
    Whether to remove the password login setting of a node pool during the node pool update 
    **Constraints** 
    This parameter is supported only during node pool updates. If it is set to **true**, no user password can be specified. 
    **Range** 
    N/A 
    **Default Value** 
    false
  --nodeList.[N].spec.login.sshKey
    optional    string    body    **Details**:
    Name of the key pair used for login
    **Constraints**:
    None
    **Options**:
    N/A
    **Default value**:
    N/A
  --nodeList.[N].spec.login.userPassword.password
    optional    string    body    If a username and a password are used to create a node, this field is shielded in the response body.
    A password must meet the following complexity requirements:
    - Contains 8 to 26 characters.
    - Contains at least three of the following character types: uppercase letters, lowercase letters, digits, and special characters (!@$%^-_=+[{}]:,./?~#*)
    - Cannot contain the username or the username spelled backwards.
    The **password** field must be salted during node creation. For details, see [Adding a Salt in the password Field When Creating a Node](add-salt.xml).
  --nodeList.[N].spec.login.userPassword.username
    optional    string    body    Login account. Defaults to **root**.
  --nodeList.[N].spec.name
    optional    string    body    **Definition** 
    Node name.
    > Specifying this field during reinstallation will change the node name, and the server name will change accordingly. By default, the current server name is used as the node name.
    
    **Constraints** 
    Enter 1 to 56 characters starting with a lowercase letter. Only lowercase letters, digits, hyphens (-), and periods (.) are allowed. 
    **Range** 
    N/A
    **Default Value**
    N/A
  --nodeList.[N].spec.runtimeConfig.containerBaseSize
    optional    integer    body    **Definition** 
    Available disk space of a single container on a node (unit: G). 
    
    If this parameter is left empty or is set to **0**, the default value is used. In OverlayFS mode, no fixed upper limit is imposed on the available space of a single container. In Device Mapper mode, the default value is **10**, and the **containerBaseSize** setting takes effect only on nodes running EulerOS[/Huawei Cloud EulerOS 2.0](tag:hws,hws_hk,ctc,cmcc) in clusters of v1.23.14-r0, v1.25.9-r0, v1.27.6-r0, v1.28.4-r0, or later. 
    
    For details about how to allocate the space for the container runtime, see [Data Disk Space Allocation](cce_01_0341.xml). 
    
    When Device Mapper is used, it is recommended that **containerBaseSize** be set to a value less than or equal to 80 GiB. If the value is too large, the container runtime may fail to be started due to long initialization. If there are special requirements for the container disk space, you can mount external or local storage. In new versions, the Device Mapper mode is used only by BMSs in the same resource pool and is being deprecated. 
    
    **Constraints** 
    > This parameter cannot be updated when a node pool is being updated. 
    
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --nodeList.[N].spec.runtimeConfig.dockerBaseSize
    optional    integer    body    **Definition** 
    Available disk space of a single container on a node (unit: G). 
    
    This parameter has been deprecated. Use **containerBaseSize**. If this parameter is left empty or is set to **0**, the default value is used. In Device Mapper mode, the default value is **10**. In OverlayFS mode, no fixed upper limit is imposed on the available space of a single container, and the **dockerBaseSize** setting takes effect only on nodes running EulerOS[/Huawei Cloud EulerOS 2.0](tag:hws,hws_hk,ctc,cmcc) in clusters of the new versions. 
    
    For details about how to allocate the space for the container runtime, see [Data Disk Space Allocation](cce_01_0341.xml). 
    
    When Device Mapper is used, it is recommended that **dockerBaseSize** be set to a value less than or equal to 80 GiB. If the value is too large, the container runtime may fail to be started due to long initialization. If there are special requirements for the container disk space, you can mount external or local storage. 
    **Constraints** 
    N/A 
    **Range** 
    N/A
    **Default Value** 
    N/A
  --nodeList.[N].spec.runtimeConfig.runtime.name
    optional    string    body    Container runtime:
    - Clusters of v1.25 or earlier: **docker**.
    - Clusters of v1.25 or later: Container runtime varies with the OS. For nodes running EulerOS 2.5 or EulerOS 2.8, the default container runtime is **docker**. For nodes running other OSs, the default container runtime is **containerd**.
  --nodeList.[N].spec.runtimeConfig.runtime.runtimeClass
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
  --nodeList.[N].spec.securityReinforcementType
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
  --nodeList.[N].spec.serverConfig.rootVolume.cmkID
    optional    string    body    **Definition** 
    CMK ID. If this parameter is left empty, the disk is not encrypted. 
    [> For details about how to obtain the key ID, see [Querying the List of CMKs](https://support.huaweicloud.com/en-us/api-dew/ListKeys.html).](tag:hws) 
    [> For details about how to obtain the key ID, see [Querying the Key List](https://support.huaweicloud.com/intl/en-us/api-dew/ListKeys.html).](tag:hws_hk) 
    
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --nodeList.[N].spec.serverConfig.rootVolume.imageID
    optional    string    body    **Definition** 
    Private image ID. > To obtain the value ID, choose **Service List** > **Compute** > **Image Management Service**, click the **Private Image** tab, click the image name, and copy the image ID on the page displayed. 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --nodeList.[N].spec.serverConfig.userTags.[N].key
    optional    string    body    Key of the cloud server label. The value cannot start with **CCE-** or **__type_baremetal**.
  --nodeList.[N].spec.serverConfig.userTags.[N].value
    optional    string    body    Value of the cloud server label.
  --nodeList.[N].spec.volumeConfig.lvmConfig
    optional    string    body    **Definition** 
    (Deprecated) Configuration item of a Docker data disk. 
    
    Example of the default configuration: 
    ``` 
    "lvmConfig":"dockerThinpool=vgpaas/90%VG;kubernetesLV=vgpaas/10%VG;diskType=evs;lvType=linear" 
    ``` 
    
    The following fields are included: 
    - **userLV**: size of the user space, for example, **vgpaas/20%VG**. 
    - **userPath**: mount path of the user space, for example, **/home/wqt-test**. 
    - **diskType**: disk type. Only **evs**, **hdd**, and **ssd** are supported. 
    - **lvType**: type of a logic volume. The value can be **linear** or **striped**. 
    - **dockerThinpool**: Docker space size, for example, **vgpaas/60%VG** 
    - **kubernetesLV**: kubelet space size, for example, **vgpaas/20%VG** 
    
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --nodeList.[N].spec.volumeConfig.storage.storageGroups.[N].cceManaged
    optional    boolean    body    Storage space for Kubernetes and runtime components. Only one group can be set to **true**. If this parameter is left blank, the default value **false** is used.
  --nodeList.[N].spec.volumeConfig.storage.storageGroups.[N].name
    optional    string    body    Name of a virtual storage group, which must be unique.
  --nodeList.[N].spec.volumeConfig.storage.storageGroups.[N].selectorNames.[N]
    optional    array<string>    body    **Definition**
    Corresponds to **name** in **storageSelectors**. One group can select multiple selectors, but one selector can be selected by only one group.
    **Constraints**
    System components cannot be separately stored in the system disk and data disks. Therefore, when the selector type is set to **system**, only one selector can be selected for a group.
    **Range**
    N/A
    **Default Value**
    N/A
  --nodeList.[N].spec.volumeConfig.storage.storageGroups.[N].virtualSpaces.[N].lvmConfig.lvType
    optional    string    body    LVM write mode. **linear** indicates the linear mode. **striped** indicates the striped mode, in which multiple disks are used to form a strip to improve disk performance.
  --nodeList.[N].spec.volumeConfig.storage.storageGroups.[N].virtualSpaces.[N].lvmConfig.path
    optional    string    body    Path to which the disk is attached. This parameter takes effect only in user configuration. The value is an absolute path. Digits, letters, periods (.), hyphens (-), and underscores (_) are allowed.
  --nodeList.[N].spec.volumeConfig.storage.storageGroups.[N].virtualSpaces.[N].name
    optional    string    body    Name of a virtualSpace.
    - **share**: share space configuration. **lvmConfig** needs to be configured. 
    - **Kubernetes**: Kubernetes space configuration. **lvmConfig** needs to be configured. 
    - **runtime**: runtime space configuration. **runtimeConfig** needs to be configured.
    - **user**: user space configuration. **lvmConfig** needs to be configured.
  --nodeList.[N].spec.volumeConfig.storage.storageGroups.[N].virtualSpaces.[N].runtimeConfig.lvType
    optional    string    body    LVM write mode. **linear** indicates the linear mode. **striped** indicates the striped mode, in which multiple disks are used to form a strip to improve disk performance.
  --nodeList.[N].spec.volumeConfig.storage.storageGroups.[N].virtualSpaces.[N].size
    optional    string    body    **Definition** 
    Size of a virtualSpace. Only integer percentages are supported, for example, 90%. 
    **Constraints** 
    - The total size of all virtualSpaces in the same storage group must be less than or equal to 100%. 
    - The size of a single virtualSpace must be greater than or equal to 1% and less than or equal to 100%. 
    **Range** 
    1% ~ 100% 
    **Default Value** 
    N/A
  --nodeList.[N].spec.volumeConfig.storage.storageSelectors.[N].matchLabels.count
    optional    string    body    Number of disks to be selected. If this parameter is left blank, all disks of this type are selected.
  --nodeList.[N].spec.volumeConfig.storage.storageSelectors.[N].matchLabels.iops
    optional    string    body    Disk iops for GPSSD2 or ESSD2. If this parameter is left unspecified, the disk iops is not limited. Example: 3000.
  --nodeList.[N].spec.volumeConfig.storage.storageSelectors.[N].matchLabels.metadataCmkid
    optional    string    body    Customer master key ID of an encrypted disk. The value is a 36-byte string.
  --nodeList.[N].spec.volumeConfig.storage.storageSelectors.[N].matchLabels.metadataEncrypted
    optional    string    body    Disk encryption identifier. **0** indicates that the disk is not encrypted, and **1** indicates that the disk is encrypted.
  --nodeList.[N].spec.volumeConfig.storage.storageSelectors.[N].matchLabels.size
    optional    string    body    Matched disk size. If this parameter is left unspecified, the disk size is not limited. Example: 100
  --nodeList.[N].spec.volumeConfig.storage.storageSelectors.[N].matchLabels.throughput
    optional    string    body    Disk throughput for GPSSD2. If this parameter is left unspecified, the disk throughput is not limited. Example: 125.
  --nodeList.[N].spec.volumeConfig.storage.storageSelectors.[N].matchLabels.volumeType
    optional    string    body    **Definition** 
    EVS disk type. Supported types include **SSD**, **GPSSD**, **SAS**, **ESSD**, and **SATA**. If this parameter is left empty, there is no restriction on the EVS disk type. 
    **Constraints** 
    N/A 
    **Range** 
    N/A
    **Default Value** 
    N/A
  --nodeList.[N].spec.volumeConfig.storage.storageSelectors.[N].name
    optional    string    body    Selector name, used as the index of **selectorNames** in **storageGroup**. Therefore, the name of each selector must be unique.
  --nodeList.[N].spec.volumeConfig.storage.storageSelectors.[N].storageType
    optional    string    body    Specifies the storage type. Currently, only **evs** (EVS volumes) and **local** (local volumes) are supported. The local storage does not support disk selection. All local disks will form a VG. Therefore, only one storageSelector of the local type is allowed.
  --nodeList.[N].spec.volumeConfig.volumeResetPolicy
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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCE AddNode/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCE AddNode/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "apiVersion": "string",
    "kind": "string",
    "nodeList": [
      {
        "serverID": "string",
        "spec": {
          "extendParam": {
            "alpha": {
              "cce/NodeImageID": "string"
            }
          },
          "hostnameConfig": {
            "type": "privateIp"
          },
          "initializedConditions": [
            {}
          ],
          "k8sOptions": {
            "labels": {
              "{*}": "value"
            },
            "maxPods": 0,
            "nicMultiqueue": "string",
            "nicThreshold": "string",
            "taints": [
              {
                "effect": "NoSchedule",
                "key": "string",
                "value": "string"
              }
            ]
          },
          "lifecycle": {
            "postInstall": "string",
            "preInstall": "string",
            "waitPostInstallFinish": true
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
          "name": "string",
          "os": "string",
          "runtimeConfig": {
            "containerBaseSize": 0,
            "dockerBaseSize": 0,
            "runtime": {
              "name": "docker",
              "runtimeClass": "runc"
            }
          },
          "securityReinforcementType": "null",
          "serverConfig": {
            "rootVolume": {
              "cmkID": "string",
              "imageID": "string"
            },
            "userTags": [
              {
                "key": "string",
                "value": "string"
              }
            ]
          },
          "volumeConfig": {
            "lvmConfig": "string",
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
            "volumeResetPolicy": "reset_managed_volumes"
          }
        }
      }
    ]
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
hcloud CCE AddNode/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  jobid
    string    **Definition** 
    ID returned after a job is submitted. This ID can be used to query the execution of the job. 
    **Constraints** 
    N/A 
    **Range**
    N/A 
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "jobid": "2ec9b78d-9368-46f3-8f29-d1a95622a568"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
