# CreateCluster

This API is used to create an empty cluster, which has only master nodes but no worker nodes. After creating a cluster by calling this API, you can add nodes by **creating nodes**(cce_02_0242.xml).


>   - The URL for cluster management is in the format of **https://Endpoint/uri, in which *uri* indicates the resource path, that is, the path for API access.
>   - By default, ICAgent is not installed when you call this API to create a cluster. If you need to install ICAgent, add "cluster.install.addons.external/install":"[{"addonTemplateName":"icagent"}]" to **annotations** in the request body. ICAgent will be automatically installed during cluster creation. ICAgent is an O&M data collection agent used by Application Performance Management (APM). It runs on each server to collect data from probes in real time. ICAgent is the prerequisite for achieving application O&M. If ICAgent is not installed, the application O&M functions cannot be used.

- Service: CCE (CCE)
- API Version: v3
- Request: `POST /api/v3/projects/{{project_id}}/clusters`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --apiVersion
    required    string    body    API version. The value is fixed at **v3** and cannot be changed.
  --kind
    required    string    body    API type. The value is fixed at **Cluster** or **cluster** and cannot be changed.
  --metadata.name
    required    string    body    Cluster name.
    
    Enter 4 to 128 characters, starting with a lowercase letter and not ending with a hyphen (-). Only lowercase letters, digits, and hyphens (-) are allowed.
  --spec.containerNetwork.mode
    required    string    body    Container network model. Select one of the following possible values:
    - **overlay_l2**: an overlay_l2 network (container tunnel network) built for containers by using OpenVSwitch (OVS).
    - **vpc-router**: an underlay_l2 network built for containers by using IPVLAN and custom VPC routes.
    [- **eni***: Cloud Native Network 2.0. This model deeply integrates the native ENI capability of VPC, uses the VPC CIDR block to allocate container addresses, and supports passthrough networking. You can use this model when creating a CCE Turbo cluster.] (tag:hws,hws_hk,dt)
  --spec.hostNetwork.subnet
    required    string    body    **Details**: 
    Network ID of the subnet where nodes will be running 
    **Constraints**: 
    None 
    **Options**: 
    N/A 
    **Default value**: 
    N/A 
    
    To obtain the value: 
    - Method 1: Log in to the VPC console and click the target subnet on the **Subnets** page. You can view the network ID on the displayed page. 
    - Method 2: Use the VPC APIs. 
      [For details, see [Querying Subnets](https://support.huaweicloud.com/en-us/api-vpc/vpc_subnet01_0003.html).](tag:hws) 
      [For details, see [Querying Subnets](https://support.huaweicloud.com/intl/en-us/api-vpc/vpc_subnet01_0003.html).](tag:hws_hk)
  --spec.hostNetwork.vpc
    required    string    body    **Details**: 
    ID of the VPC where nodes will be running 
    **Constraints**: 
    None 
    **Options**: 
    N/A 
    **Default value**: 
    N/A 
    
    To obtain the value: 
    - Method 1: Log in to the VPC console and view the VPC ID in the VPC details page. 
    - Method 2: Use the VPC API to query the subnet list and obtain the value of **neutron_subnet_id** in the response. 
      [For details, see [Querying VPCs](https://support.huaweicloud.com/en-us/api-vpc/vpc_api01_0003.html).](tag:hws) 
      [For details, see [Querying VPCs](https://support.huaweicloud.com/intl/en-us/api-vpc/vpc_api01_0003.html).](tag:hws_hk)
  --metadata.alias
    optional    string    body    Cluster alias, used for display in the CCE interface. This name can be modified after creation.
    
    Naming rules: it must start with a lowercase letter and can only consist of lowercase letters, numbers, and hyphens (-), with a length range of 4-128 characters, and cannot end with a hyphen (-).
    
    The alias cannot be the same as the name or alias of other clusters.
    
    In the request body for creating or updating a cluster, if the cluster alias is not specified or is empty, it will be the same as the cluster name. In the response body for querying a cluster, the cluster alias will always be returned. If it is not configured, the cluster name will be returned.
  --metadata.annotations.{*}
    optional    string    body    **Details**: 
    Cluster annotations in the format of key-value pairs
    
    ``` 
    "annotations": { 
    "key1" : "value1", 
    "key2" : "value2" 
    } 
    ``` 
    **Constraints**: 
    This field is not stored in the database and is only used to specify the add-ons to be installed in the cluster. 
    **Options**: 
    N/A 
    **Default value**: 
    N/A 
    
    > - Annotations are not used to identify or select objects. The metadata in annotations may be small or large, structured or unstructured, and may include characters that are not allowed in labels. 
    > - You can install ICAgent during cluster creation by adding the key-value pair **"cluster.install.addons.external/install": "[{\\"addonTemplateName\\":\\"icagent\\"}]"**.
  --metadata.creationTimestamp
    optional    string    body    **Details**: 
    Time when a cluster was created 
    **Constraints**: 
    The value is automatically recorded during cluster creation and cannot be specified. 
    **Options**: 
    N/A 
    **Default value**: 
    N/A
  --metadata.labels.{*}
    optional    string    body    Cluster labels, in the format of key-value pairs.
    
    >  The value of this field is automatically generated by the system and is used by the frontend to identify the features supported by the cluster during the upgrade. Customized values are invalid.
  --metadata.timezone
    optional    string    body    **Details**: 
    Time zone of a cluster. The time zone must be included in [IANA Time Zone Database](https://www.iana.org/time-zones), for example, **Asia/Shanghai**. 
    **Constraints**: 
    None 
    **Options**: 
    N/A 
    **Default value**: 
    N/A
  --metadata.uid
    optional    string    body    Cluster ID, which uniquely identifies a resource. The value is automatically generated after the object is created. A user-defined value will not take effect.
  --metadata.updateTimestamp
    optional    string    body    **Details**: 
    Time when a cluster was updated 
    **Constraints**: 
    The value is automatically recorded during cluster updates and cannot be specified. 
    **Options**: 
    N/A 
    **Default value**: 
    N/A
  --spec.agencyName
    optional    string    body    **Definition**
    Agency used by a cluster. This agency is used to generate temporary access credentials for components in the cluster. It will be used when resources of other related cloud services are automatically created in the cluster. If this parameter is not transferred or is an empty string, the cluster automatically uses the CCE system agency cce_admin_trust or cce_cluster_agency. 
    
    [> For details, see [System Agencies](https://support.huaweicloud.com/en-us/usermanual-cce/cce_10_0556.html).](tag:hws) 
    [> For details, see [System Agencies](https://support.huaweicloud.com/intl/en-us/usermanual-cce/cce_10_0556.html).](tag:hws_hk) 
    
    **Constraints** 
    Only clusters of v1.27 and later support this parameter. 
    **Range** 
    N/A 
    **Default Value** 
    An empty string
  --spec.authentication.authenticatingProxy.ca
    optional    string    body    X509 CA certificate (Base64-encoded) configured in authenticating_proxy mode. This field is mandatory when the cluster authentication mode is **authenticating_proxy**.
    
    
    Maximum size: 1 MB
  --spec.authentication.authenticatingProxy.cert
    optional    string    body    Client certificate issued by the X509 CA certificate configured in authenticating_proxy mode, which is used for authentication from kube-apiserver to the extended API server. (The value must be Base64-encoded.) This field is mandatory when the cluster authentication mode is **authenticating_proxy**.
  --spec.authentication.authenticatingProxy.privateKey
    optional    string    body    Private key of the client certificate issued by the X509 CA certificate configured in authenticating_proxy mode, which is used for authentication from kube-apiserver to the extended API server. The private key used by the Kubernetes cluster does not support password encryption. Use an unencrypted private key. (The value must be Base64-encoded.) This field is mandatory when the cluster authentication mode is **authenticating_proxy**.
  --spec.authentication.mode
    optional    string    body    Cluster authentication mode.
    - Clusters of Kubernetes v1.11 or earlier support **x509**, **rbac**, and **authenticating_proxy**. Defaults to **x509**.
    - Clusters of Kubernetes v1.13 or later support **rbac** and **authenticating_proxy**. Defaults to **rbac**.
  --spec.az
    optional    string    body    **Details**: AZ (being deprecated). 
    [For details about AZs supported by CCE, see [Regions and Endpoints](https://console.huaweicloud.com/en-us/apiexplorer/#/endpoint/CCE).](tag:hws) 
    [For details about AZs supported by CCE, see [Regions and Endpoints](https://console-intl.huaweicloud.com/apiexplorer/#/endpoint/CCE).](tag:hws_hk) 
    **Constraints**: 
    This field is only returned by a query API.
  --spec.billingMode
    optional    integer    body    Billing mode of a cluster. 
    - **0**: pay-per-use
    [-1: yearly/monthly](tag:hws,hws_hk)
    
    Defaults to pay-per-use.
  --spec.category
    optional    string    body    Cluster type:
    - **CCE**: CCE cluster.
    CCE cluster supports hybrid deployment of VMs and bare-metal servers (BMSs), and heterogeneous nodes such as GPU- and NPU-enabled nodes. You can run your containers in a secure and stable container runtime environment based on a high-performance network model.
    [- **Turbo**: CCE Turbo cluster.
    CCE Turbo clusters run on the cloud native 2.0 infrastructure that features software-hardware synergy to support passthrough networking, high security and reliability, and intelligent scheduling.] (tag:hws,hws_hk,dt)
  --spec.certificateAuthority.data
    optional    string    body    **Definition**
    Base64-encoded root certificate of a CCE cluster.
    **Constraints**
    This field is returned only when a specified cluster is obtained.
    **Options**
    N/A
    **Default value**
    N/A
  --spec.clusterOps.alarm.alarmRuleTemplateId
    optional    string    body    The alarm template ID is transferred when the alarm assistant is enabled. By default, the alarm rule template in the container scenario is used.
  --spec.clusterOps.alarm.promEnterpriseProjectID
    optional    string    body    Enter the enterprise project ID of the AOM Prometheus instance when enabling the alarm assistant. 
    If the Prometheus plug-in is not installed or the AOM instance is not interconnected, this parameter does not need to be specified and the alarm center will not create metric alarm rules.
  --spec.clusterOps.alarm.promInstanceID
    optional    string    body    Specifies the ID of the AOM Prometheus instance when the alarm assistant is enabled. 
    If the Prometheus plug-in is not installed or the AOM instance is not interconnected, this parameter does not need to be specified and 
    the alarm center will not create metric alarm rules.
  --spec.clusterOps.alarm.topics.[N]
    optional    array<string>    body    Contact group list. Enter the SMN topic name, configure alarm contact groups, manage subscription terminals by group, and receive alarm information.
  --spec.clusterTags.[N].key
    optional    string    body    **Details**: 
    Key 
    **Constraints**: 
    None 
    **Options**: 
    - The value cannot be empty and cannot start or end with spaces. A maximum of 128 characters is supported. 
    - The value can contain letters, digits, and spaces in UTF-8 format. 
    - The value can contain the following special characters: _.:=+-@ 
    - The value cannot start with **\_sys\_**. 
    
    **Default value**: 
    N/A
  --spec.clusterTags.[N].value
    optional    string    body    Value.
    - Can be null but not the default. Max characters: 255.
    - Use letters, digits, and spaces in UTF-8 format.
    - Can contain the following special characters: **_.:/=+-@**.
  --spec.configurationsOverride.[N].configurations.[N].name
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
  --spec.configurationsOverride.[N].configurations.[N].value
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
  --spec.configurationsOverride.[N].name
    optional    string    body    Component name.
  --spec.containerNetwork.cidr
    optional    string    body    Container CIDR block. Recommended: 10.0.0.0/12-19, 172.16.0.0/16-19, or 192.168.0.0/16-19. If the selected CIDR block conflicts with existing ones, an error will be reported.
    
    Not editable after the cluster is created. (deprecated. A specified **cidrs** will make **cidr** invalid.)
  --spec.containerNetwork.cidrs.[N].cidr
    optional    string    body    Container CIDR block. Recommended: 10.0.0.0/12-19, 172.16.0.0/16-19, and 192.168.0.0/16-19
  --spec.customSan.[N]
    optional    array<string>    body    Custom SAN field in the server certificate of the cluster API server, which must comply with the SSL and X509 format specifications.
    
    1. Duplicate names are not allowed.
    2. Must comply with the IP address and domain name formats.
    
    Example:
    ```
    SAN 1: DNS Name=example.com
    SAN 2: DNS Name=www.example.com
    SAN 3: DNS Name=example.net
    SAN 4: IP Address=93.184.216.34
    ```
  --spec.deletionProtection
    optional    boolean    body    **Definition** 
    Cluster deletion protection, which prevents the deletion of a cluster when this function is enabled 
    **Constraints** 
    N/A
    **Range** 
    - **true**: Cluster deletion protection is enabled. 
    - **false**: Cluster deletion protection is disabled. 
    
    **Default Value** 
    The default value is false.
  --spec.description
    optional    string    body    **Details**: 
    Cluster description, for example, which purpose the cluster is intended to serve. By default, this parameter is left unspecified. To modify cluster description after a cluster is created, call the [API for updating a specified cluster](cce_02_0240.xml) or go to the cluster details page on the CCE console. 
    **Constraints**: 
    Only UTF-8 encoding is supported. The length must be less than or equal to 200 bytes. 
    **Options**: 
    N/A 
    **Default value**: 
    N/A
  --spec.enableAutoResizing
    optional    boolean    body    **Definition** 
    Whether to enable automatic flavor upgrades for CCE standard/Turbo clusters. 
    **Constraints** 
    The automatic flavor upgrade function is restricted. Supported clusters:
    - Version: v1.27 or later 
    - Flavor: cce.s2.* supports automatic flavor upgrades. 
    
    **Range**
    - **true**: automatic flavor upgrades are enabled. 
    - **false**: automatic flavor upgrades are disabled. 
    
    **Default Value** 
    The default value is **false**.
  --spec.enableAutopilot
    optional    boolean    body    **Details**: 
    Whether the cluster is a CCE Autopilot cluster 
    **Constraints**: 
    None 
    **Options**: 
    - **true**: Create a CCE Autopilot cluster. 
    - **false**: Create a CCE standard or Turbo cluster. 
    **Default value**: 
    **false**
  --spec.enableDistMgt
    optional    boolean    body    **Definition**
    Whether to enable support for remote clouds 
    **Constraints** 
    Only CCE Turbo clusters support this function. 
    **Range** 
    - **true**: Support for remote clouds is enabled. 
    - **false**: Support for remote clouds is not enabled. 
    
    **Default Value** 
    The default value is false.
  --spec.enableMasterVolumeEncryption
    optional    boolean    body    System disks and data disks of the cluster controller node are encrypted. The AES_256 encryption algorithm is used by default. CCE and Turbo cluster versions 1.25 and later are supported. After a cluster is created, it cannot be modified. After this function is enabled, disk read and write performance may be impaired.
  --spec.encryptionConfig.kmsKeyID
    optional    string    body    **Details**: 
    KMS key ID 
    - In the API for creating a cluster, if the **mode** field is set to **Default**, there is no need to specify this field. If the **mode** field is set to **KMS**, you can specify a value for this field. If this parameter is left blank, the default KMS key is used by default. If the default key does not exist, DEW will automatically create a default key (**cce/default**) for the user. To ensure proper cluster functionality, it is important to use a valid KMS key. Refrain from deleting or disabling the key before the cluster lifecycle is complete, as this may cause exceptions. Once a key has been configured for a cluster, it cannot be modified. 
    - In the cluster query API, if the **mode** field is set to **Default**, the returned value of this field is empty. If the **mode** field is set to **KMS**, the specific key ID will be returned. 
    **Constraints**: 
    None 
    **Options**: 
    N/A 
    **Default value**: 
    N/A
  --spec.encryptionConfig.mode
    optional    string    body    **Details**: 
    Encryption mode. Either encryption using the CCE-managed key or KMS key can be configured. 
    **Constraints**: 
    None 
    **Options**: 
    - **Default**: Encryption is performed using the CCE-managed key. 
    - **KMS**: KMS encryption is used. 
    **Default value**: 
    Default
  --spec.eniNetwork.eniSubnetCIDR
    optional    string    body    ENI subnet CIDR (being discarded)
  --spec.eniNetwork.eniSubnetId
    optional    string    body    **Definition** 
    IPv4 subnet ID of the subnet where an elastic network interface resides.
    **Constraints** 
    IPv6 is not supported. This field will be deprecated. Use **subnets** instead. 
    **Range** 
    N/A 
    **Default Value** 
    N/A 
    
    To obtain the value: 
    - Method 1: Log in to the VPC console and click the target subnet on the **Subnets** page. You can view the IPv4 subnet ID on the displayed page. 
    - Method 2: Use the VPC API to query the subnet list and obtain the value of **neutron_subnet_id** in the response. 
    [For details, see [Querying Subnets](https://support.huaweicloud.com/en-us/api-vpc/vpc_subnet01_0003.html).](tag:hws) 
    [For details, see [Querying Subnets](https://support.huaweicloud.com/intl/en-us/api-vpc/vpc_subnet01_0003.html).](tag:hws_hk)
  --spec.eniNetwork.subnets.[N].subnetID
    optional    string    body    **Details**: 
    ID of the IPv4 subnet where the container network interfaces are in 
    **Constraints**: 
    IPv6 is not supported. 
    **Options**: 
    N/A 
    **Default value**: 
    N/A 
    
    To obtain the value: 
    
    - Method 1: Log in to the VPC console and click the target subnet on the **Subnets** page. You can view the IPv4 subnet ID on the displayed page. 
    - Method 2: Use the VPC API to query the subnet list and obtain the value of **neutron_subnet_id** in the response.
      [For details, see [Querying Subnets](https://support.huaweicloud.com/en-us/api-vpc/vpc_subnet01_0003.html).](tag:hws) 
      [For details, see [Querying Subnets](https://support.huaweicloud.com/intl/en-us/api-vpc/vpc_subnet01_0003.html).](tag:hws_hk)
  --spec.extendParam.alpha.cce/fixPoolMask
    optional    string    body    Number of mask bits of the fixed IP address pool of the container network model. This field is supported only for the VPC network model (vpc-router).
    
    This parameter determines the number of container IP addresses that can be allocated to a node. The maximum number of pods that can be created on a node is decided by this parameter and **maxPods** set during node creation.
    For details, see [Maximum Number of Pods That Can Be Created on a Node](maxPods.xml).
    
    For integer characters, the value ranges from 24 to 28.
  --spec.extendParam.clusterAZ
    optional    string    body    AZ of master nodes in the cluster.
    
    [For details about AZs supported by CCE, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?CCE).](tag:hws)
    [For details about AZs supported by CCE, see [Regions and Endpoints](https://developer.huaweicloud.com/intl/en-us/endpoint?CCE).](tag:hws_hk)
    - **multi_az**: (Optional) The cluster will span across AZs. This field is configurable only for high-availability clusters.
    - *AZ of the dedicated cloud computing pool*: The cluster will be deployed in the AZ of Dedicated Cloud (DeC). This parameter is mandatory for dedicated CCE clusters.
  --spec.extendParam.clusterExternalIP
    optional    string    body    **Details**: 
    EIP of a cluster control plane node. After an EIP is bound to the control plane node, you can access the cluster management plane APIs through the EIP. 
    **Constraints**: 
    None 
    **Options**: 
    N/A 
    **Default value**: 
    N/A
  --spec.extendParam.decMasterFlavor
    optional    string    body    Specifications of the master node in the dedicated hybrid cluster.
  --spec.extendParam.dockerUmaskMode
    optional    string    body    Default UmaskMode configuration of Docker in a cluster. The value can be **secure** or **normal**. If this parameter is not specified, **normal** is used by default.
  --spec.extendParam.dssMasterVolumes
    optional    string    body    Whether the system and data disks of a master node use dedicated distributed storage. If this parameter is omitted or left unspecified, EVS disks are used by default.
    
    This parameter is mandatory for dedicated CCE clusters. It is in the following format:
    
    ```
    <rootVol.dssPoolID>.<rootVol.volType>;<dataVol.dssPoolID>.<dataVol.volType>
    ```
    
    Field description:
    - **rootVol** is the system disk. **dataVol** is the data disk.
    - **dssPoolID** indicates the ID of the DSS storage pool.
    - **volType** indicates the storage volume type of the DSS storage pool, such as SAS and SSD.
    
    Example: c950ee97-587c-4f24-8a74-3367e3da570f.sas;6edbc2f4-1507-44f8-ac0d-eed1d2608d38.ssd
    
    > This field cannot be configured for non-dedicated CCE clusters.
  --spec.extendParam.enterpriseProjectId
    optional    string    body    ID of the enterprise project that a cluster belongs to.
    >   - An enterprise project can be configured only after the enterprise project function is enabled.
    >   - The enterprise project to which the cluster belongs must be the same as that to which other cloud service resources associated with the cluster belong.
  --spec.extendParam.isAutoPay
    optional    string    body    Whether to deduct fees automatically.
    - **true**: Enable automatic fee deduction.
    - **false**: Do not enable automatic fee deduction.
    > This field is valid when **billingMode** is set to **1**. If not specified, auto fee deduction is not enabled.
  --spec.extendParam.isAutoRenew
    optional    string    body    Whether auto renewal is enabled.
    - **true**: Auto renewal is enabled.
    - **false**: Auto renewal is not enabled.
    > This field is valid when **billingMode** is set to **1**. If not specified, auto renewal is not enabled.
  --spec.extendParam.kubeProxyMode
    optional    string    body    Service forwarding mode. Three modes are available:
    
    - **nftables**: supported only by clusters of v1.35 and later. This is a next-generation forwarding mode that can replace iptables. It features efficient rule management, better performance, and native support for IPv6. It is applicable to various Service scales and cluster scenarios, and meets the requirements of high-concurrency short connections and large-sized clusters.
    - **iptables**: Traditional kube-proxy uses iptables rules to implement Service load balancing. In this mode, too many iptables rules will be generated when many Services are deployed. In addition, non-incremental updates will cause latency and even tangible performance issues in the case of service traffic spikes.
    - **ipvs**: Optimized kube-proxy mode with higher throughput and faster speed. This mode supports incremental updates and can keep connections uninterrupted during Service updates. It is suitable for large-sized clusters.
    
    > This parameter has been deprecated. If this parameter and **kubeProxyMode** in **ClusterSpec** are specified at the same time, the latter is used.
  --spec.extendParam.kubernetes.io/cpuManagerPolicy
    optional    string    body    Cluster CPU management policy. The value can be **none** or **static**. Defaults to **none**.
    - **none**: CPU cores will not be exclusively allocated to workload pods. Select this value if you want a large pool of shareable CPU cores.
    - **static**: CPU cores can be exclusively allocated to workload pods. Select this value if your workload is sensitive to latency in CPU cache and scheduling.[ In a CCE Turbo cluster, this setting is valid only for nodes where common containers, not Kata containers, run.](tag:hws,hws_hk,dt)
  --spec.extendParam.orderID
    optional    string    body    Order ID. This field is returned in the response when the cluster is yearly/monthly-billed with auto payment enabled.
  --spec.extendParam.periodNum
    optional    integer    body    Subscription duration. The value can be:
    - If **periodType** is **month**, the value ranges from **1** to **9**.
    - If **periodType** is **year**, the value ranges from **1** to **3**.
    > This field is valid and mandatory when **billingMode** is set to **1**.
  --spec.extendParam.periodType
    optional    string    body    - **month**: The unit is month.
    - **year**: The unit is year.
    > This option is valid and mandatory only when **billingMode** is set to **1** (yearly/monthly billing).
  --spec.extendParam.upgradefrom
    optional    string    body    **Details**: 
    Records of how a cluster is upgraded to its current version 
    **Constraints**: 
    This field is only returned by a query API. 
    **Options**: 
    N/A 
    **Default value**: 
    N/A
  --spec.flavor
    optional    string    body    **Details**: 
    Cluster specifications. Specifications of clusters of v1.15 or later can be changed after they are created. For details, see [Modifying Cluster Specifications](ResizeCluster.xml). Configure this parameter based on actual service requirements. 
    **Constraints**: 
    None 
    **Options**: 
    - **cce.s1.small**: a small-scale CCE cluster with one control plane node and a maximum of 50 worker nodes 
    - **cce.s1.medium**: a medium-scale CCE cluster with one control plane node and a maximum of 200 worker nodes 
    - **cce.s1.large**: a large-scale CCE cluster with one control plane node and a maximum of 1,000 worker nodes 
    - **cce.s2.small**: a small-scale CCE cluster with three control plane nodes and a maximum of 50 worker nodes 
    - **cce.s2.medium**: a medium-scale CCE cluster with three control plane nodes and a maximum of 200 worker nodes 
    - **cce.s2.large**: a large-scale CCE cluster with three control plane nodes and a maximum of 1,000 worker nodes 
    - **cce.s2.xlarge**: an ultra-large-scale CCE cluster with three control plane nodes and a maximum of 2,000 worker nodes 
    [- **cce.s3.small**: a small-scale CCE cluster with five control plane nodes and a maximum of 50 worker nodes](tag:hcs,hcs_sm) 
    [- **cce.s3.medium**: a medium-scale CCE cluster with five control plane nodes and a maximum of 200 worker nodes](tag:hcs,hcs_sm) 
    [- **cce.s3.large**: a large-scale CCE cluster with five control plane nodes and a maximum of 1,000 worker nodes](tag:hcs,hcs_sm) 
    [- **cce.s3.xlarge**: an ultra-large-scale CCE cluster with five control plane nodes and a maximum of 2,000 worker nodes](tag:hcs,hcs_sm) 
    
    [Special cluster specifications in DeC are as follows:](tag:hws,hws_hk,hcs,hcs_sm) 
    [- **cce.dec.s1.small**: a small-scale DeC CCE cluster with one control plane node and a maximum of 50 worker nodes)](tag:hws,hws_hk) 
    [- **cce.dec.s1.medium**: a medium-scale DeC CCE cluster with one control plane node and a maximum of 200 worker nodes)](tag:hws,hws_hk) 
    [- **cce.dec.s1.large**: a large-scale DeC CCE cluster with one control plane node and a maximum of 1,000 worker nodes)](tag:hws,hws_hk) 
    [- **cce.dec.s1.xlarge**: an ultra-large-scale DeC CCE cluster with one control plane node and a maximum of 2,000 worker nodes)](tag:hws,hws_hk) 
    [- **cce.dec.s2.small**: a small-scale DeC CCE cluster with three control plane nodes and a maximum of 50 worker nodes)](tag:hws,hws_hk) 
    [- **cce.dec.s2.medium**: a medium-scale DeC CCE cluster with three control plane nodes and a maximum of 200 worker nodes)](tag:hws,hws_hk) 
    [- **cce.dec.s2.large**: a large-scale DeC CCE cluster with three control plane nodes and a maximum of 1,000 worker nodes)](tag:hws,hws_hk) 
    [- **cce.dec.s2.xlarge**: an ultra-large-scale DeC CCE cluster with three control plane nodes and a maximum of 2,000 worker nodes)](tag:hws,hws_hk) 
    [- **cce.dec.s3.small**: a small-scale DeC CCE cluster with five control plane nodes and a maximum of 50 worker nodes)](tag:hcs,hcs_sm) 
    [- **cce.dec.s3.medium**: a medium-scale DeC CCE cluster with five control plane nodes and a maximum of 200 worker nodes)](tag:hcs,hcs_sm) 
    [- **cce.dec.s3.large**: a large-scale DeC CCE cluster with five control plane nodes and a maximum of 1,000 worker nodes)](tag:hcs,hcs_sm) 
    [- **cce.dec.s3.xlarge**: an ultra-large-scale DeC CCE cluster with five control plane nodes and a maximum of 2,000 worker nodes)](tag:hcs,hcs_sm) 
    
    **Default value**: 
    cce.s1.small
    [the DeC cloud scenario defaults to cce.dec.s1.small](tag:hws,hws_hk,hcs,hcs_sm)
    
    > The fields in the parameters are described as follows: 
    > - **s1**: specifies a cluster with one control plane node. If the control plane node is faulty, the cluster will become unavailable, but running workloads in the cluster are not affected. 
    > - **s2**: specifies an HA cluster with three control plane nodes. If one of the control plane nodes is faulty, the cluster is still available. 
    [> - **s3**: specifies an ultra-HA cluster with five control plane nodes. If two of the control plane nodes are faulty, the cluster is still available.](tag:hcs,hcs_sm) 
    [> - **dec**: specifies a DeC CCE cluster. For example, **cce.dec.s1.small** specifies a small-scale DeC CCE cluster with one control plane node and a maximum of 50 worker nodes.](tag:hws,hws_hk) 
    > - **small**: specifies that a cluster can manage a maximum of 50 worker nodes. 
    > - **medium**: specifies that a cluster can manage a maximum of 200 worker nodes. 
    > - **large**: specifies that a cluster can manage a maximum of 1,000 worker nodes. 
    > - **xlarge**: specifies that a cluster can manage a maximum of 2,000 worker nodes.
  --spec.hostNetwork.SecurityGroup
    optional    string    body    Default worker node security group ID of the cluster. If specified, the cluster will be bound to the target security group. Otherwise, the system will automatically create a default worker node security group for you. The default worker node security group needs to allow access from certain ports to ensure normal communications.[ For details, see [How Do I Harden the Automatically Created Security Group Rules for CCE Cluster Nodes](https://support.huaweicloud.com/en-us/cce_faq/cce_faq_00265.html).](tag:hws)[ For details, see [How Do I Harden the Automatically Created Security Group Rules for CCE Cluster Nodes](https://support.huaweicloud.com/intl/en-us/cce_faq/cce_faq_00265.html).](tag:hws_hk)
  --spec.hostNetwork.controlPlaneSecurityGroup
    optional    string    body    **Details**: 
    ID of the master node security group in a cluster 
    **Constraints**: 
    The value is automatically generated after the object is created. A user-defined value will not take effect. 
    **Options**: 
    N/A 
    **Default value**: 
    N/A
  --spec.ipv6enable
    optional    boolean    body    Whether the cluster supports IPv6 addresses. This field is supported in clusters of v1.15 and later versions.
  --spec.kubeProxyMode
    optional    string    body    Service forwarding mode. Three modes are available:
    
    - **nftables**: supported only by clusters of v1.35 and later. This is a next-generation forwarding mode that can replace iptables. It features efficient rule management, better performance, and native support for IPv6. It is applicable to various Service scales and cluster scenarios, and meets the requirements of high-concurrency short connections and large-sized clusters.
    - **iptables**: Traditional kube-proxy uses iptables rules to implement Service load balancing. In this mode, too many iptables rules will be generated when many Services are deployed. In addition, non-incremental updates will cause latency and even tangible performance issues in the case of service traffic spikes.
    - **ipvs**: Optimized kube-proxy mode with higher throughput and faster speed. This mode supports incremental updates and can keep connections uninterrupted during Service updates. It is suitable for large-sized clusters.
    
    > nftables for clusters of v1.35 and later and iptables for clusters earlier than v1.35
  --spec.kubernetesSvcIpRange
    optional    string    body    Service CIDR blocks for Kubernetes clusterIPs. This field is available only for clusters of v1.11.7 and later. If this parameter is not specified during cluster creation, the default value **10.247.0.0/16** will be used. This parameter is deprecated. Use **serviceNetwork** instead. The new field contains the IPv4 CIDR blocks.
  --spec.legacyVersion
    optional    string    body    **Details**: 
    (Deprecated) Outdated version of CCE clusters, which serves no practical purpose and is only used to showcase the cluster version and platform version combination. The version number is globally unique. For example, if the cluster **version** is **va.b** and the **platformVersion** is **cce.X.Y**, the value of **legacyVersion** is **va.b.X-rY**. 
    **Constraints**: 
    None 
    **Options**: 
    N/A 
    **Default value**: 
    N/A
  --spec.masters.[N].availabilityZone
    optional    string    body    **Details**: 
    AZ where a control plane node is located. The AZ name must be specified. 
    [For details about AZs supported by CCE, see [Regions and Endpoints](https://console.huaweicloud.com/en-us/apiexplorer/#/endpoint/CCE).](tag:hws) 
    [For details about AZs supported by CCE, see [Regions and Endpoints](https://console-intl.huaweicloud.com/apiexplorer/#/endpoint/CCE).](tag:hws_hk) 
    **Constraints**: 
    None 
    **Options**: 
    N/A 
    **Default value**: 
    N/A
  --spec.masters.[N].faultDomain
    optional    string    body    Failure domain.
    1. This field can be specified only when the failure domain feature has been enabled in the system. Otherwise, the verification fails.
    2. This field is supported only in single-AZ scenarios and the AZ must be explicitly specified.
  --spec.masters.[N].flavor
    optional    string    body    Flavor.
  --spec.offloadCluster
    optional    boolean    body    CCE Turbo cluster
  --spec.platformVersion
    optional    string    body    CCE cluster platform version, indicating the internal version under the cluster version (**version**). Platform versions are used to trace iterations in a major cluster version. They are unique within a major cluster version and recounted when the major cluster version changes. This parameter cannot be customized. When you create a cluster, the latest corresponding platform version is automatically selected.
    
    The format of **platformVersion** is **cce.X.Y**.
    - **X**: internal feature version, indicating changes in features, patches, or OS support in the cluster version. The value starts from **1** and increases monotonically.
    - **Y**: patch version of an internal feature version. It is used only for software package update after the feature version is brought online. No other modification is involved. The value starts from **0** and increases monotonically.
  --spec.publicAccess.cidrs.[N]
    optional    array<string>    body    Trustlist CIDR block
  --spec.secretConfig.disableDefaultAddonCredSecret
    optional    boolean    body    **Definition** 
    Whether to disable the default add-on credentials (the **paas.elb** and **paas.aksk** secrets) in a cluster. The secret data is the temporary AK/SK data. Some add-ons use it as the IAM credential to access other cloud services when no custom agency is configured. 
    [For details, see [Disabling a Statically Stored Temporary Credential in a Cluster](https://support.huaweicloud.com/en-us/usermanual-cce/cce_10_1111.html).](tag:hws) 
    [For details, see [Disabling a Statically Stored Temporary Credential in a Cluster](https://support.huaweicloud.com/intl/en-us/usermanual-cce/cce_10_1111.html).](tag:hws_hk) 
    
    **Constraints** 
    These secrets can be disabled only when all add-ons that need to access cloud services in the cluster have been configured with custom agencies. 
    
    **Range** 
    - **true**: The default add-on credentials are disabled. 
    - **false**: The default add-on credentials are enabled. 
    
    **Default Value** 
    **true** for newly created clusters
  --spec.secretConfig.disableDefaultImagePullSecret
    optional    boolean    body    **Definition** 
    Whether to disable the default image access credential (the **default-secret** secret) in a cluster. The secret data is the temporary login command for SWR, which is used to pull private images from SWR. 
    [For details, see [Disabling a Statically Stored Temporary Credential in a Cluster](https://support.huaweicloud.com/en-us/usermanual-cce/cce_10_1111.html).](tag:hws) 
    [For details, see [Disabling a Statically Stored Temporary Credential in a Cluster](https://support.huaweicloud.com/intl/en-us/usermanual-cce/cce_10_1111.html).](tag:hws_hk) 
    
    **Constraints** 
    To ensure reliable image pulls, workloads in a cluster must not use **default-secret** as the image pull credential. Instead, they should rely on password-free image pulls or a custom image pull secret. Otherwise, image pulls may fail once the default secret is disabled. 
    
    **Range** 
    - **true**: The default image access credential is disabled. 
    - **false**: The default image access credential is enabled. 
    
    **Default Value** 
    false
  --spec.secretConfig.disableNodeAgencyCredSecret
    optional    boolean    body    **Definition** 
    Whether to disable the node credential (the **node-agency-cred** secret) in a cluster. The secret data is the temporary AK/SK data. The system components installed on the node use this credential by default. 
    [For details, see [Disabling a Statically Stored Temporary Credential in a Cluster](https://support.huaweicloud.com/en-us/usermanual-cce/cce_10_1111.html).](tag:hws) 
    [For details, see [Disabling a Statically Stored Temporary Credential in a Cluster](https://support.huaweicloud.com/intl/en-us/usermanual-cce/cce_10_1111.html).](tag:hws_hk) 
    
    **Constraints** Ensure that each node or node pool is configured with an agency that includes at least both the **cce:node:get** and **cce::assumeAgencyForPodIdentity** permissions. Without these permissions, disabling the secret may lead to node installation failures and runtime exceptions. 
    
    **Range** 
    - **true**: The node credential is disabled. 
    - **false**: The node credential is enabled. 
    
    **Default Value** 
    false
  --spec.serviceNetwork.IPv4CIDR
    optional    string    body    **Details**: 
    Value range of the Kubernetes clusterIP IPv4 CIDR block 
    **Constraints**: 
    None 
    **Options**: 
    N/A 
    **Default value**: 
    10.247.0.0/16
  --spec.serviceNetwork.IPv6CIDR
    optional    string    body    **Details**: 
    Value range of the Kubernetes clusterIP IPv6 CIDR block
    **Constraints**: 
    IPv6 Service CIDR blocks can be configured only for CCE Turbo clusters with IPv6 dual stack enabled. 
    **Options**: 
    N/A
    **Default value**: 
    Default value for a CCE Turbo cluster: **fc00::/112** 
    Default value for a CCE standard cluster: **fd00:1234::/120**
  --spec.supportIstio
    optional    boolean    body    Whether Istio is supported.
  --spec.type
    optional    string    body    **Definition** 
    Control plane node architecture 
    **Constraints** 
    N/A 
    **Range** 
    - **VirtualMachine**: The control plane node is an x86 server. 
    - [**ARM64**: The control plane node is an Arm-based Kunpeng server.](tag:hws,hws_hk,hcs) 
    
    **Default Value** 
    VirtualMachine[ or ARM64 when there are not enough VMs](tag:hws,hws_hk,hcs)
  --spec.version
    optional    string    body    **Details**: 
    Cluster version, which mirrors the baseline version of the Kubernetes community. The latest commercial version is recommended. 
    [> For details about the Kubernetes version policy, see [Kubernetes Version Policy](https://support.huaweicloud.com/en-us/bulletin-cce/cce_bulletin_0033.html).](tag:hws) 
    [> For details about the Kubernetes version policy, see [Kubernetes Version Policy](https://support.huaweicloud.com/intl/en-us/bulletin-cce/cce_bulletin_0033.html).](tag:hws_hk) 
    
    You can create clusters of the latest three versions on the CCE console. To learn which cluster versions are available, log in to the CCE console, create a cluster, and check the supported cluster versions. You can call APIs to create clusters of other versions. However, these cluster versions will be gradually terminated. For details about the support policy, see the CCE announcement. 
    **Constraints**: 
    The value must be in the format of **vX.Y[.Z[-rN]]**, for example, **v1.30**, **v1.30.0**, or **v1.30.0-r0**. Specifying either of these values will create a cluster of version 1.30. 
    - **X**: major version in the Kubernetes community 
    - **Y**: minor version in the Kubernetes community 
    - **Z**: patch version in the Kubernetes community 
    [- **N**: CCE patch version. For details about CCE patch versions, see [Patch Versions](https://support.huaweicloud.com/en-us/bulletin-cce/cce_10_0405.html).](tag:hws) 
    [- **N**: CCE patch version. For details about CCE patch versions, see [Patch Versions](https://support.huaweicloud.com/intl/en-us/bulletin-cce/cce_10_0405.html).](tag:hws_hk) 
    
    **Options**: 
    N/A 
    **Default value**: 
    - If this parameter is left empty, a cluster of the latest version is created by default. 
    - If a baseline cluster version is specified but the R version is not specified, a cluster of the latest R version will be created by default. It is a good practice not to specify the R version. 
    
    [> - CCE Turbo clusters of v1.19 and later versions are commercially available.](tag:hws,hws_hk,dt) 
    [> - CCE Turbo clusters of v1.23 and later versions are commercially available.](tag:hcs,g42,sbc)
  --status.conditions.[N].lastProbeTime
    optional    string    body    **Definition**:
      Time when the status was last checked
    **Constraints**:
      N/A
    **Range**:
      N/A
      **Default Value**:
      N/A
  --status.conditions.[N].lastTransitTime
    optional    string    body    **Definition**:
      Time when the status was last changed
    **Constraints**:
      N/A
    **Range**:
      N/A
      **Default Value**:
      N/A
  --status.conditions.[N].message
    optional    string    body    **Definition**:
      Detailed description of the condition
    **Constraints**:
      N/A
    **Range**:
      N/A
      **Default Value**:
      N/A
  --status.conditions.[N].reason
    optional    string    body    **Definition**:
      Reason why the status was last changed
    **Constraints**:
      N/A
    **Range**:
      - When type is set to ClusterCertificate or ClusterCustomCertificate, the options are as follows:
      - CertificateValid: The certificate status is normal.
      - CertificateExpiringWithin180Days: The certificate validity period is less than 180 days.
      - CertificateExpiringWithin30Days: The certificate validity period is less than 30 days.
      - CertificateExpired: The certificate has expired.
      - When type is set to CertificateRotation or CustomCertificateRotation, the options are as follows:
      - RotationInProgress: The job is being updated.
      - RotationSucceeded: The update is successful.
      - RotationFailed: The update fails.
      
      **Default Value**:
      N/A
  --status.conditions.[N].status
    optional    string    body    **Definition**:
      Current status of the condition
    **Constraints**:
      N/A
    **Range**:
      - "True"
      - "False"
      
      **Default Value**:
      N/A
  --status.conditions.[N].type
    optional    string    body    **Definition**:
      Status type
    **Constraints**:
      N/A
    **Range**:
      - "AgencyAvailable": custom agency status of the CCE cluster.
      - "ClusterCertificate": status of the CCE cluster certificate.
      - Status of the self-owned certificate of the "ClusterCustomCertificate": CCE cluster.
      - "CertificateRotation": certificate update status of the CCE cluster.
      - Update status of the self-owned certificate of the "CustomCertificateRotation": CCE cluster.
      - "OpenIDConnectProcessing": The OpenID Connect feature is being enabled for the CCE cluster.
      - Whether the OIDC feature is successfully enabled for the "OpenIDConnectProcessSuccess": CCE cluster.
      - Status of the OIDC feature that fails to be enabled for the "OpenIDConnectProcessFailed": CCE cluster.
      
      **Default Value**:
      N/A
  --status.deleteOption
    optional    object    body    Whether to delete configurations. This parameter is contained only in the response to the deletion request.
  --status.deleteStatus
    optional    object    body    Whether to delete the status information. This parameter is contained only in the response to the deletion request.
  --status.endpoints.[N].type
    optional    string    body    Type of the cluster access address.
    - **Internal**: address for internal network access
    - **External**: address for external network access
  --status.endpoints.[N].url
    optional    string    body    Access address of kube-apiserver in the cluster.
  --status.isLocked
    optional    boolean    body    The CBC resource is locked.
  --status.jobID
    optional    string    body    **Details**: 
    ID of the job associated with the current cluster status. It supports: 
    - ID of the associated job returned during cluster creation. You can use it to obtain the auxiliary job information for creating a cluster. 
    - ID of the associated job returned when a cluster fails to be deleted or is being deleted. If this parameter is not empty, you can use the job ID to obtain the auxiliary job information for deleting a cluster. 
    
    **Constraints**: 
    None 
    **Options**: 
    N/A 
    
    > Job information is short-lived and is only used for tracking the progress of short-term jobs. Do not use it for cluster status query or other scenarios.
  --status.lockScene
    optional    string    body    Scenario where the CBC resource is locked.
  --status.lockSource
    optional    string    body    Resource locking.
  --status.lockSourceId
    optional    string    body    ID of the locked resource.
  --status.message
    optional    string    body    Detailed information about why the cluster changes to the current state. This parameter is returned if the cluster is not in the Available state.
  --status.phase
    optional    string    body    Cluster status. Possible values:
    - **Available**: The cluster is running properly.
    - **Unavailable**: The cluster is exhibiting unexpected behavior. Manually delete the cluster.
    - **ScalingUp**: Nodes are being added to the cluster.
    - **ScalingDown**: The cluster is being downsized to fewer nodes.
    - **Creating**: The cluster is being created.
    - **Deleting**: The cluster is being deleted.
    - **Upgrading**: The cluster is being upgraded.
    - **Resizing**: Cluster specifications are being changed.
    - **RollingBack**: The cluster is being rolled back.
    - **RollbackFailed**: The rollback is abnormal.
    - **Empty**: The cluster has no resources.
    - **Error**: The cluster is exhibiting unexpected behavior. Try manually delete the cluster.
  --status.reason
    optional    string    body    Reason of cluster state change. This parameter is returned if the cluster is not in the Available state.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCE CreateCluster/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCE CreateCluster/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "apiVersion": "string",
    "kind": "string",
    "metadata": {
      "alias": "string",
      "annotations": {
        "{*}": "value"
      },
      "creationTimestamp": "string",
      "labels": {
        "{*}": "value"
      },
      "name": "string",
      "timezone": "string",
      "uid": "string",
      "updateTimestamp": "string"
    },
    "spec": {
      "agencyName": "string",
      "authentication": {
        "authenticatingProxy": {
          "ca": "string",
          "cert": "string",
          "privateKey": "string"
        },
        "mode": "string"
      },
      "az": "string",
      "billingMode": 0,
      "category": "CCE",
      "certificateAuthority": {
        "data": "string"
      },
      "clusterOps": {
        "alarm": {
          "alarmRuleTemplateId": "string",
          "promEnterpriseProjectID": "string",
          "promInstanceID": "string",
          "topics": [
            {}
          ]
        }
      },
      "clusterTags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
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
      "containerNetwork": {
        "cidr": "string",
        "cidrs": [
          {
            "cidr": "string"
          }
        ],
        "mode": "overlay_l2"
      },
      "customSan": [
        {}
      ],
      "deletionProtection": true,
      "description": "string",
      "enableAutoResizing": true,
      "enableAutopilot": true,
      "enableDistMgt": true,
      "enableMasterVolumeEncryption": true,
      "encryptionConfig": {
        "kmsKeyID": "c8e90454-62ed-4588-b1c1-bbb6d405fb71",
        "mode": "KMS"
      },
      "eniNetwork": {
        "eniSubnetCIDR": "string",
        "eniSubnetId": "string",
        "subnets": [
          {
            "subnetID": "string"
          }
        ]
      },
      "extendParam": {
        "alpha": {
          "cce/fixPoolMask": "string"
        },
        "clusterAZ": "string",
        "clusterExternalIP": "string",
        "decMasterFlavor": "string",
        "dockerUmaskMode": "string",
        "dssMasterVolumes": "string",
        "enterpriseProjectId": "string",
        "isAutoPay": "string",
        "isAutoRenew": "string",
        "kubeProxyMode": "string",
        "kubernetes": {
          "io/cpuManagerPolicy": "string"
        },
        "orderID": "string",
        "periodNum": 0,
        "periodType": "string",
        "upgradefrom": "string"
      },
      "flavor": "string",
      "hostNetwork": {
        "SecurityGroup": "string",
        "controlPlaneSecurityGroup": "string",
        "subnet": "string",
        "vpc": "string"
      },
      "ipv6enable": true,
      "kubeProxyMode": "nftables",
      "kubernetesSvcIpRange": "string",
      "legacyVersion": "string",
      "masters": [
        {
          "availabilityZone": "string",
          "faultDomain": "FD1",
          "flavor": "string"
        }
      ],
      "offloadCluster": true,
      "platformVersion": "string",
      "publicAccess": {
        "cidrs": [
          {}
        ]
      },
      "secretConfig": {
        "disableDefaultAddonCredSecret": true,
        "disableDefaultImagePullSecret": true,
        "disableNodeAgencyCredSecret": true
      },
      "serviceNetwork": {
        "IPv4CIDR": "string",
        "IPv6CIDR": "string"
      },
      "supportIstio": true,
      "type": "VirtualMachine",
      "version": "string"
    },
    "status": {
      "conditions": [
        {
          "lastProbeTime": "string",
          "lastTransitTime": "string",
          "message": "string",
          "reason": "string",
          "status": "string",
          "type": "AgencyAvailable"
        }
      ],
      "deleteOption": {},
      "deleteStatus": {},
      "endpoints": [
        {
          "type": "string",
          "url": "string"
        }
      ],
      "isLocked": true,
      "jobID": "string",
      "lockScene": "string",
      "lockSource": "string",
      "lockSourceId": "string",
      "message": "string",
      "phase": "string",
      "reason": "string"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CCE CreateCluster/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  kind
    string    API type. The value is fixed at **Cluster** or **cluster** and cannot be changed.
  apiVersion
    string    API version. The value is fixed at **v3** and cannot be changed.
  metadata.name
    string    Cluster name.
    
    Enter 4 to 128 characters, starting with a lowercase letter and not ending with a hyphen (-). Only lowercase letters, digits, and hyphens (-) are allowed.
  metadata.uid
    string    Cluster ID, which uniquely identifies a resource. The value is automatically generated after the object is created. A user-defined value will not take effect.
  metadata.alias
    string    Cluster alias, used for display in the CCE interface. This name can be modified after creation.
    
    Naming rules: it must start with a lowercase letter and can only consist of lowercase letters, numbers, and hyphens (-), with a length range of 4-128 characters, and cannot end with a hyphen (-).
    
    The alias cannot be the same as the name or alias of other clusters.
    
    In the request body for creating or updating a cluster, if the cluster alias is not specified or is empty, it will be the same as the cluster name. In the response body for querying a cluster, the cluster alias will always be returned. If it is not configured, the cluster name will be returned.
  metadata.annotations.{*}
    string    **Details**: 
    Cluster annotations in the format of key-value pairs
    
    ``` 
    "annotations": { 
    "key1" : "value1", 
    "key2" : "value2" 
    } 
    ``` 
    **Constraints**: 
    This field is not stored in the database and is only used to specify the add-ons to be installed in the cluster. 
    **Options**: 
    N/A 
    **Default value**: 
    N/A 
    
    > - Annotations are not used to identify or select objects. The metadata in annotations may be small or large, structured or unstructured, and may include characters that are not allowed in labels. 
    > - You can install ICAgent during cluster creation by adding the key-value pair **"cluster.install.addons.external/install": "[{\\"addonTemplateName\\":\\"icagent\\"}]"**.
  metadata.labels.{*}
    string    Cluster labels, in the format of key-value pairs.
    
    >  The value of this field is automatically generated by the system and is used by the frontend to identify the features supported by the cluster during the upgrade. Customized values are invalid.
  metadata.creationTimestamp
    string    **Details**: 
    Time when a cluster was created 
    **Constraints**: 
    The value is automatically recorded during cluster creation and cannot be specified. 
    **Options**: 
    N/A 
    **Default value**: 
    N/A
  metadata.updateTimestamp
    string    **Details**: 
    Time when a cluster was updated 
    **Constraints**: 
    The value is automatically recorded during cluster updates and cannot be specified. 
    **Options**: 
    N/A 
    **Default value**: 
    N/A
  metadata.timezone
    string    **Details**: 
    Time zone of a cluster. The time zone must be included in [IANA Time Zone Database](https://www.iana.org/time-zones), for example, **Asia/Shanghai**. 
    **Constraints**: 
    None 
    **Options**: 
    N/A 
    **Default value**: 
    N/A
  spec.category
    string    Cluster type:
    - **CCE**: CCE cluster.
    CCE cluster supports hybrid deployment of VMs and bare-metal servers (BMSs), and heterogeneous nodes such as GPU- and NPU-enabled nodes. You can run your containers in a secure and stable container runtime environment based on a high-performance network model.
    [- **Turbo**: CCE Turbo cluster.
    CCE Turbo clusters run on the cloud native 2.0 infrastructure that features software-hardware synergy to support passthrough networking, high security and reliability, and intelligent scheduling.] (tag:hws,hws_hk,dt)
  spec.agencyName
    string    **Definition**
    Agency used by a cluster. This agency is used to generate temporary access credentials for components in the cluster. It will be used when resources of other related cloud services are automatically created in the cluster. If this parameter is not transferred or is an empty string, the cluster automatically uses the CCE system agency cce_admin_trust or cce_cluster_agency. 
    
    [> For details, see [System Agencies](https://support.huaweicloud.com/en-us/usermanual-cce/cce_10_0556.html).](tag:hws) 
    [> For details, see [System Agencies](https://support.huaweicloud.com/intl/en-us/usermanual-cce/cce_10_0556.html).](tag:hws_hk) 
    
    **Constraints** 
    Only clusters of v1.27 and later support this parameter. 
    **Range** 
    N/A 
    **Default Value** 
    An empty string
  spec.type
    string    **Definition** 
    Control plane node architecture 
    **Constraints** 
    N/A 
    **Range** 
    - **VirtualMachine**: The control plane node is an x86 server. 
    - [**ARM64**: The control plane node is an Arm-based Kunpeng server.](tag:hws,hws_hk,hcs) 
    
    **Default Value** 
    VirtualMachine[ or ARM64 when there are not enough VMs](tag:hws,hws_hk,hcs)
  spec.flavor
    string    **Details**: 
    Cluster specifications. Specifications of clusters of v1.15 or later can be changed after they are created. For details, see [Modifying Cluster Specifications](ResizeCluster.xml). Configure this parameter based on actual service requirements. 
    **Constraints**: 
    None 
    **Options**: 
    - **cce.s1.small**: a small-scale CCE cluster with one control plane node and a maximum of 50 worker nodes 
    - **cce.s1.medium**: a medium-scale CCE cluster with one control plane node and a maximum of 200 worker nodes 
    - **cce.s1.large**: a large-scale CCE cluster with one control plane node and a maximum of 1,000 worker nodes 
    - **cce.s2.small**: a small-scale CCE cluster with three control plane nodes and a maximum of 50 worker nodes 
    - **cce.s2.medium**: a medium-scale CCE cluster with three control plane nodes and a maximum of 200 worker nodes 
    - **cce.s2.large**: a large-scale CCE cluster with three control plane nodes and a maximum of 1,000 worker nodes 
    - **cce.s2.xlarge**: an ultra-large-scale CCE cluster with three control plane nodes and a maximum of 2,000 worker nodes 
    [- **cce.s3.small**: a small-scale CCE cluster with five control plane nodes and a maximum of 50 worker nodes](tag:hcs,hcs_sm) 
    [- **cce.s3.medium**: a medium-scale CCE cluster with five control plane nodes and a maximum of 200 worker nodes](tag:hcs,hcs_sm) 
    [- **cce.s3.large**: a large-scale CCE cluster with five control plane nodes and a maximum of 1,000 worker nodes](tag:hcs,hcs_sm) 
    [- **cce.s3.xlarge**: an ultra-large-scale CCE cluster with five control plane nodes and a maximum of 2,000 worker nodes](tag:hcs,hcs_sm) 
    
    [Special cluster specifications in DeC are as follows:](tag:hws,hws_hk,hcs,hcs_sm) 
    [- **cce.dec.s1.small**: a small-scale DeC CCE cluster with one control plane node and a maximum of 50 worker nodes)](tag:hws,hws_hk) 
    [- **cce.dec.s1.medium**: a medium-scale DeC CCE cluster with one control plane node and a maximum of 200 worker nodes)](tag:hws,hws_hk) 
    [- **cce.dec.s1.large**: a large-scale DeC CCE cluster with one control plane node and a maximum of 1,000 worker nodes)](tag:hws,hws_hk) 
    [- **cce.dec.s1.xlarge**: an ultra-large-scale DeC CCE cluster with one control plane node and a maximum of 2,000 worker nodes)](tag:hws,hws_hk) 
    [- **cce.dec.s2.small**: a small-scale DeC CCE cluster with three control plane nodes and a maximum of 50 worker nodes)](tag:hws,hws_hk) 
    [- **cce.dec.s2.medium**: a medium-scale DeC CCE cluster with three control plane nodes and a maximum of 200 worker nodes)](tag:hws,hws_hk) 
    [- **cce.dec.s2.large**: a large-scale DeC CCE cluster with three control plane nodes and a maximum of 1,000 worker nodes)](tag:hws,hws_hk) 
    [- **cce.dec.s2.xlarge**: an ultra-large-scale DeC CCE cluster with three control plane nodes and a maximum of 2,000 worker nodes)](tag:hws,hws_hk) 
    [- **cce.dec.s3.small**: a small-scale DeC CCE cluster with five control plane nodes and a maximum of 50 worker nodes)](tag:hcs,hcs_sm) 
    [- **cce.dec.s3.medium**: a medium-scale DeC CCE cluster with five control plane nodes and a maximum of 200 worker nodes)](tag:hcs,hcs_sm) 
    [- **cce.dec.s3.large**: a large-scale DeC CCE cluster with five control plane nodes and a maximum of 1,000 worker nodes)](tag:hcs,hcs_sm) 
    [- **cce.dec.s3.xlarge**: an ultra-large-scale DeC CCE cluster with five control plane nodes and a maximum of 2,000 worker nodes)](tag:hcs,hcs_sm) 
    
    **Default value**: 
    cce.s1.small
    [the DeC cloud scenario defaults to cce.dec.s1.small](tag:hws,hws_hk,hcs,hcs_sm)
    
    > The fields in the parameters are described as follows: 
    > - **s1**: specifies a cluster with one control plane node. If the control plane node is faulty, the cluster will become unavailable, but running workloads in the cluster are not affected. 
    > - **s2**: specifies an HA cluster with three control plane nodes. If one of the control plane nodes is faulty, the cluster is still available. 
    [> - **s3**: specifies an ultra-HA cluster with five control plane nodes. If two of the control plane nodes are faulty, the cluster is still available.](tag:hcs,hcs_sm) 
    [> - **dec**: specifies a DeC CCE cluster. For example, **cce.dec.s1.small** specifies a small-scale DeC CCE cluster with one control plane node and a maximum of 50 worker nodes.](tag:hws,hws_hk) 
    > - **small**: specifies that a cluster can manage a maximum of 50 worker nodes. 
    > - **medium**: specifies that a cluster can manage a maximum of 200 worker nodes. 
    > - **large**: specifies that a cluster can manage a maximum of 1,000 worker nodes. 
    > - **xlarge**: specifies that a cluster can manage a maximum of 2,000 worker nodes.
  spec.version
    string    **Details**: 
    Cluster version, which mirrors the baseline version of the Kubernetes community. The latest commercial version is recommended. 
    [> For details about the Kubernetes version policy, see [Kubernetes Version Policy](https://support.huaweicloud.com/en-us/bulletin-cce/cce_bulletin_0033.html).](tag:hws) 
    [> For details about the Kubernetes version policy, see [Kubernetes Version Policy](https://support.huaweicloud.com/intl/en-us/bulletin-cce/cce_bulletin_0033.html).](tag:hws_hk) 
    
    You can create clusters of the latest three versions on the CCE console. To learn which cluster versions are available, log in to the CCE console, create a cluster, and check the supported cluster versions. You can call APIs to create clusters of other versions. However, these cluster versions will be gradually terminated. For details about the support policy, see the CCE announcement. 
    **Constraints**: 
    The value must be in the format of **vX.Y[.Z[-rN]]**, for example, **v1.30**, **v1.30.0**, or **v1.30.0-r0**. Specifying either of these values will create a cluster of version 1.30. 
    - **X**: major version in the Kubernetes community 
    - **Y**: minor version in the Kubernetes community 
    - **Z**: patch version in the Kubernetes community 
    [- **N**: CCE patch version. For details about CCE patch versions, see [Patch Versions](https://support.huaweicloud.com/en-us/bulletin-cce/cce_10_0405.html).](tag:hws) 
    [- **N**: CCE patch version. For details about CCE patch versions, see [Patch Versions](https://support.huaweicloud.com/intl/en-us/bulletin-cce/cce_10_0405.html).](tag:hws_hk) 
    
    **Options**: 
    N/A 
    **Default value**: 
    - If this parameter is left empty, a cluster of the latest version is created by default. 
    - If a baseline cluster version is specified but the R version is not specified, a cluster of the latest R version will be created by default. It is a good practice not to specify the R version. 
    
    [> - CCE Turbo clusters of v1.19 and later versions are commercially available.](tag:hws,hws_hk,dt) 
    [> - CCE Turbo clusters of v1.23 and later versions are commercially available.](tag:hcs,g42,sbc)
  spec.platformVersion
    string    CCE cluster platform version, indicating the internal version under the cluster version (**version**). Platform versions are used to trace iterations in a major cluster version. They are unique within a major cluster version and recounted when the major cluster version changes. This parameter cannot be customized. When you create a cluster, the latest corresponding platform version is automatically selected.
    
    The format of **platformVersion** is **cce.X.Y**.
    - **X**: internal feature version, indicating changes in features, patches, or OS support in the cluster version. The value starts from **1** and increases monotonically.
    - **Y**: patch version of an internal feature version. It is used only for software package update after the feature version is brought online. No other modification is involved. The value starts from **0** and increases monotonically.
  spec.legacyVersion
    string    **Details**: 
    (Deprecated) Outdated version of CCE clusters, which serves no practical purpose and is only used to showcase the cluster version and platform version combination. The version number is globally unique. For example, if the cluster **version** is **va.b** and the **platformVersion** is **cce.X.Y**, the value of **legacyVersion** is **va.b.X-rY**. 
    **Constraints**: 
    None 
    **Options**: 
    N/A 
    **Default value**: 
    N/A
  spec.description
    string    **Details**: 
    Cluster description, for example, which purpose the cluster is intended to serve. By default, this parameter is left unspecified. To modify cluster description after a cluster is created, call the [API for updating a specified cluster](cce_02_0240.xml) or go to the cluster details page on the CCE console. 
    **Constraints**: 
    Only UTF-8 encoding is supported. The length must be less than or equal to 200 bytes. 
    **Options**: 
    N/A 
    **Default value**: 
    N/A
  spec.customSan.[N]
    array<string>    Custom SAN field in the server certificate of the cluster API server, which must comply with the SSL and X509 format specifications.
    
    1. Duplicate names are not allowed.
    2. Must comply with the IP address and domain name formats.
    
    Example:
    ```
    SAN 1: DNS Name=example.com
    SAN 2: DNS Name=www.example.com
    SAN 3: DNS Name=example.net
    SAN 4: IP Address=93.184.216.34
    ```
  spec.ipv6enable
    boolean    Whether the cluster supports IPv6 addresses. This field is supported in clusters of v1.15 and later versions.
  spec.offloadCluster
    boolean    CCE Turbo cluster
  spec.hostNetwork.vpc
    string    **Details**: 
    ID of the VPC where nodes will be running 
    **Constraints**: 
    None 
    **Options**: 
    N/A 
    **Default value**: 
    N/A 
    
    To obtain the value: 
    - Method 1: Log in to the VPC console and view the VPC ID in the VPC details page. 
    - Method 2: Use the VPC API to query the subnet list and obtain the value of **neutron_subnet_id** in the response. 
      [For details, see [Querying VPCs](https://support.huaweicloud.com/en-us/api-vpc/vpc_api01_0003.html).](tag:hws) 
      [For details, see [Querying VPCs](https://support.huaweicloud.com/intl/en-us/api-vpc/vpc_api01_0003.html).](tag:hws_hk)
  spec.hostNetwork.subnet
    string    **Details**: 
    Network ID of the subnet where nodes will be running 
    **Constraints**: 
    None 
    **Options**: 
    N/A 
    **Default value**: 
    N/A 
    
    To obtain the value: 
    - Method 1: Log in to the VPC console and click the target subnet on the **Subnets** page. You can view the network ID on the displayed page. 
    - Method 2: Use the VPC APIs. 
      [For details, see [Querying Subnets](https://support.huaweicloud.com/en-us/api-vpc/vpc_subnet01_0003.html).](tag:hws) 
      [For details, see [Querying Subnets](https://support.huaweicloud.com/intl/en-us/api-vpc/vpc_subnet01_0003.html).](tag:hws_hk)
  spec.hostNetwork.SecurityGroup
    string    Default worker node security group ID of the cluster. If specified, the cluster will be bound to the target security group. Otherwise, the system will automatically create a default worker node security group for you. The default worker node security group needs to allow access from certain ports to ensure normal communications.[ For details, see [How Do I Harden the Automatically Created Security Group Rules for CCE Cluster Nodes](https://support.huaweicloud.com/en-us/cce_faq/cce_faq_00265.html).](tag:hws)[ For details, see [How Do I Harden the Automatically Created Security Group Rules for CCE Cluster Nodes](https://support.huaweicloud.com/intl/en-us/cce_faq/cce_faq_00265.html).](tag:hws_hk)
  spec.hostNetwork.controlPlaneSecurityGroup
    string    **Details**: 
    ID of the master node security group in a cluster 
    **Constraints**: 
    The value is automatically generated after the object is created. A user-defined value will not take effect. 
    **Options**: 
    N/A 
    **Default value**: 
    N/A
  spec.containerNetwork.mode
    string    Container network model. Select one of the following possible values:
    - **overlay_l2**: an overlay_l2 network (container tunnel network) built for containers by using OpenVSwitch (OVS).
    - **vpc-router**: an underlay_l2 network built for containers by using IPVLAN and custom VPC routes.
    [- **eni***: Cloud Native Network 2.0. This model deeply integrates the native ENI capability of VPC, uses the VPC CIDR block to allocate container addresses, and supports passthrough networking. You can use this model when creating a CCE Turbo cluster.] (tag:hws,hws_hk,dt)
  spec.containerNetwork.cidr
    string    Container CIDR block. Recommended: 10.0.0.0/12-19, 172.16.0.0/16-19, or 192.168.0.0/16-19. If the selected CIDR block conflicts with existing ones, an error will be reported.
    
    Not editable after the cluster is created. (deprecated. A specified **cidrs** will make **cidr** invalid.)
  spec.containerNetwork.cidrs.[N].cidr
    string    Container CIDR block. Recommended: 10.0.0.0/12-19, 172.16.0.0/16-19, and 192.168.0.0/16-19
  spec.eniNetwork.eniSubnetId
    string    **Definition** 
    IPv4 subnet ID of the subnet where an elastic network interface resides.
    **Constraints** 
    IPv6 is not supported. This field will be deprecated. Use **subnets** instead. 
    **Range** 
    N/A 
    **Default Value** 
    N/A 
    
    To obtain the value: 
    - Method 1: Log in to the VPC console and click the target subnet on the **Subnets** page. You can view the IPv4 subnet ID on the displayed page. 
    - Method 2: Use the VPC API to query the subnet list and obtain the value of **neutron_subnet_id** in the response. 
    [For details, see [Querying Subnets](https://support.huaweicloud.com/en-us/api-vpc/vpc_subnet01_0003.html).](tag:hws) 
    [For details, see [Querying Subnets](https://support.huaweicloud.com/intl/en-us/api-vpc/vpc_subnet01_0003.html).](tag:hws_hk)
  spec.eniNetwork.eniSubnetCIDR
    string    ENI subnet CIDR (being discarded)
  spec.eniNetwork.subnets.[N].subnetID
    string    **Details**: 
    ID of the IPv4 subnet where the container network interfaces are in 
    **Constraints**: 
    IPv6 is not supported. 
    **Options**: 
    N/A 
    **Default value**: 
    N/A 
    
    To obtain the value: 
    
    - Method 1: Log in to the VPC console and click the target subnet on the **Subnets** page. You can view the IPv4 subnet ID on the displayed page. 
    - Method 2: Use the VPC API to query the subnet list and obtain the value of **neutron_subnet_id** in the response.
      [For details, see [Querying Subnets](https://support.huaweicloud.com/en-us/api-vpc/vpc_subnet01_0003.html).](tag:hws) 
      [For details, see [Querying Subnets](https://support.huaweicloud.com/intl/en-us/api-vpc/vpc_subnet01_0003.html).](tag:hws_hk)
  spec.serviceNetwork.IPv4CIDR
    string    **Details**: 
    Value range of the Kubernetes clusterIP IPv4 CIDR block 
    **Constraints**: 
    None 
    **Options**: 
    N/A 
    **Default value**: 
    10.247.0.0/16
  spec.serviceNetwork.IPv6CIDR
    string    **Details**: 
    Value range of the Kubernetes clusterIP IPv6 CIDR block
    **Constraints**: 
    IPv6 Service CIDR blocks can be configured only for CCE Turbo clusters with IPv6 dual stack enabled. 
    **Options**: 
    N/A
    **Default value**: 
    Default value for a CCE Turbo cluster: **fc00::/112** 
    Default value for a CCE standard cluster: **fd00:1234::/120**
  spec.authentication.mode
    string    Cluster authentication mode.
    - Clusters of Kubernetes v1.11 or earlier support **x509**, **rbac**, and **authenticating_proxy**. Defaults to **x509**.
    - Clusters of Kubernetes v1.13 or later support **rbac** and **authenticating_proxy**. Defaults to **rbac**.
  spec.authentication.authenticatingProxy.ca
    string    X509 CA certificate (Base64-encoded) configured in authenticating_proxy mode. This field is mandatory when the cluster authentication mode is **authenticating_proxy**.
    
    
    Maximum size: 1 MB
  spec.authentication.authenticatingProxy.cert
    string    Client certificate issued by the X509 CA certificate configured in authenticating_proxy mode, which is used for authentication from kube-apiserver to the extended API server. (The value must be Base64-encoded.) This field is mandatory when the cluster authentication mode is **authenticating_proxy**.
  spec.authentication.authenticatingProxy.privateKey
    string    Private key of the client certificate issued by the X509 CA certificate configured in authenticating_proxy mode, which is used for authentication from kube-apiserver to the extended API server. The private key used by the Kubernetes cluster does not support password encryption. Use an unencrypted private key. (The value must be Base64-encoded.) This field is mandatory when the cluster authentication mode is **authenticating_proxy**.
  spec.publicAccess.cidrs.[N]
    array<string>    Trustlist CIDR block
  spec.billingMode
    integer    Billing mode of a cluster. 
    - **0**: pay-per-use
    [-1: yearly/monthly](tag:hws,hws_hk)
    
    Defaults to pay-per-use.
  spec.masters.[N].availabilityZone
    string    **Details**: 
    AZ where a control plane node is located. The AZ name must be specified. 
    [For details about AZs supported by CCE, see [Regions and Endpoints](https://console.huaweicloud.com/en-us/apiexplorer/#/endpoint/CCE).](tag:hws) 
    [For details about AZs supported by CCE, see [Regions and Endpoints](https://console-intl.huaweicloud.com/apiexplorer/#/endpoint/CCE).](tag:hws_hk) 
    **Constraints**: 
    None 
    **Options**: 
    N/A 
    **Default value**: 
    N/A
  spec.masters.[N].flavor
    string    Flavor.
  spec.masters.[N].faultDomain
    string    Failure domain.
    1. This field can be specified only when the failure domain feature has been enabled in the system. Otherwise, the verification fails.
    2. This field is supported only in single-AZ scenarios and the AZ must be explicitly specified.
  spec.kubernetesSvcIpRange
    string    Service CIDR blocks for Kubernetes clusterIPs. This field is available only for clusters of v1.11.7 and later. If this parameter is not specified during cluster creation, the default value **10.247.0.0/16** will be used. This parameter is deprecated. Use **serviceNetwork** instead. The new field contains the IPv4 CIDR blocks.
  spec.clusterTags.[N].key
    string    **Details**: 
    Key 
    **Constraints**: 
    None 
    **Options**: 
    - The value cannot be empty and cannot start or end with spaces. A maximum of 128 characters is supported. 
    - The value can contain letters, digits, and spaces in UTF-8 format. 
    - The value can contain the following special characters: _.:=+-@ 
    - The value cannot start with **\_sys\_**. 
    
    **Default value**: 
    N/A
  spec.clusterTags.[N].value
    string    Value.
    - Can be null but not the default. Max characters: 255.
    - Use letters, digits, and spaces in UTF-8 format.
    - Can contain the following special characters: **_.:/=+-@**.
  spec.kubeProxyMode
    string    Service forwarding mode. Three modes are available:
    
    - **nftables**: supported only by clusters of v1.35 and later. This is a next-generation forwarding mode that can replace iptables. It features efficient rule management, better performance, and native support for IPv6. It is applicable to various Service scales and cluster scenarios, and meets the requirements of high-concurrency short connections and large-sized clusters.
    - **iptables**: Traditional kube-proxy uses iptables rules to implement Service load balancing. In this mode, too many iptables rules will be generated when many Services are deployed. In addition, non-incremental updates will cause latency and even tangible performance issues in the case of service traffic spikes.
    - **ipvs**: Optimized kube-proxy mode with higher throughput and faster speed. This mode supports incremental updates and can keep connections uninterrupted during Service updates. It is suitable for large-sized clusters.
    
    > nftables for clusters of v1.35 and later and iptables for clusters earlier than v1.35
  spec.az
    string    **Details**: AZ (being deprecated). 
    [For details about AZs supported by CCE, see [Regions and Endpoints](https://console.huaweicloud.com/en-us/apiexplorer/#/endpoint/CCE).](tag:hws) 
    [For details about AZs supported by CCE, see [Regions and Endpoints](https://console-intl.huaweicloud.com/apiexplorer/#/endpoint/CCE).](tag:hws_hk) 
    **Constraints**: 
    This field is only returned by a query API.
  spec.extendParam.clusterAZ
    string    AZ of master nodes in the cluster.
    
    [For details about AZs supported by CCE, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?CCE).](tag:hws)
    [For details about AZs supported by CCE, see [Regions and Endpoints](https://developer.huaweicloud.com/intl/en-us/endpoint?CCE).](tag:hws_hk)
    - **multi_az**: (Optional) The cluster will span across AZs. This field is configurable only for high-availability clusters.
    - *AZ of the dedicated cloud computing pool*: The cluster will be deployed in the AZ of Dedicated Cloud (DeC). This parameter is mandatory for dedicated CCE clusters.
  spec.extendParam.dssMasterVolumes
    string    Whether the system and data disks of a master node use dedicated distributed storage. If this parameter is omitted or left unspecified, EVS disks are used by default.
    
    This parameter is mandatory for dedicated CCE clusters. It is in the following format:
    
    ```
    <rootVol.dssPoolID>.<rootVol.volType>;<dataVol.dssPoolID>.<dataVol.volType>
    ```
    
    Field description:
    - **rootVol** is the system disk. **dataVol** is the data disk.
    - **dssPoolID** indicates the ID of the DSS storage pool.
    - **volType** indicates the storage volume type of the DSS storage pool, such as SAS and SSD.
    
    Example: c950ee97-587c-4f24-8a74-3367e3da570f.sas;6edbc2f4-1507-44f8-ac0d-eed1d2608d38.ssd
    
    > This field cannot be configured for non-dedicated CCE clusters.
  spec.extendParam.enterpriseProjectId
    string    ID of the enterprise project that a cluster belongs to.
    >   - An enterprise project can be configured only after the enterprise project function is enabled.
    >   - The enterprise project to which the cluster belongs must be the same as that to which other cloud service resources associated with the cluster belong.
  spec.extendParam.kubeProxyMode
    string    Service forwarding mode. Three modes are available:
    
    - **nftables**: supported only by clusters of v1.35 and later. This is a next-generation forwarding mode that can replace iptables. It features efficient rule management, better performance, and native support for IPv6. It is applicable to various Service scales and cluster scenarios, and meets the requirements of high-concurrency short connections and large-sized clusters.
    - **iptables**: Traditional kube-proxy uses iptables rules to implement Service load balancing. In this mode, too many iptables rules will be generated when many Services are deployed. In addition, non-incremental updates will cause latency and even tangible performance issues in the case of service traffic spikes.
    - **ipvs**: Optimized kube-proxy mode with higher throughput and faster speed. This mode supports incremental updates and can keep connections uninterrupted during Service updates. It is suitable for large-sized clusters.
    
    > This parameter has been deprecated. If this parameter and **kubeProxyMode** in **ClusterSpec** are specified at the same time, the latter is used.
  spec.extendParam.clusterExternalIP
    string    **Details**: 
    EIP of a cluster control plane node. After an EIP is bound to the control plane node, you can access the cluster management plane APIs through the EIP. 
    **Constraints**: 
    None 
    **Options**: 
    N/A 
    **Default value**: 
    N/A
  spec.extendParam.alpha.cce/fixPoolMask
    string    Number of mask bits of the fixed IP address pool of the container network model. This field is supported only for the VPC network model (vpc-router).
    
    This parameter determines the number of container IP addresses that can be allocated to a node. The maximum number of pods that can be created on a node is decided by this parameter and **maxPods** set during node creation.
    For details, see [Maximum Number of Pods That Can Be Created on a Node](maxPods.xml).
    
    For integer characters, the value ranges from 24 to 28.
  spec.extendParam.decMasterFlavor
    string    Specifications of the master node in the dedicated hybrid cluster.
  spec.extendParam.dockerUmaskMode
    string    Default UmaskMode configuration of Docker in a cluster. The value can be **secure** or **normal**. If this parameter is not specified, **normal** is used by default.
  spec.extendParam.kubernetes.io/cpuManagerPolicy
    string    Cluster CPU management policy. The value can be **none** or **static**. Defaults to **none**.
    - **none**: CPU cores will not be exclusively allocated to workload pods. Select this value if you want a large pool of shareable CPU cores.
    - **static**: CPU cores can be exclusively allocated to workload pods. Select this value if your workload is sensitive to latency in CPU cache and scheduling.[ In a CCE Turbo cluster, this setting is valid only for nodes where common containers, not Kata containers, run.](tag:hws,hws_hk,dt)
  spec.extendParam.orderID
    string    Order ID. This field is returned in the response when the cluster is yearly/monthly-billed with auto payment enabled.
  spec.extendParam.periodType
    string    - **month**: The unit is month.
    - **year**: The unit is year.
    > This option is valid and mandatory only when **billingMode** is set to **1** (yearly/monthly billing).
  spec.extendParam.periodNum
    integer    Subscription duration. The value can be:
    - If **periodType** is **month**, the value ranges from **1** to **9**.
    - If **periodType** is **year**, the value ranges from **1** to **3**.
    > This field is valid and mandatory when **billingMode** is set to **1**.
  spec.extendParam.isAutoRenew
    string    Whether auto renewal is enabled.
    - **true**: Auto renewal is enabled.
    - **false**: Auto renewal is not enabled.
    > This field is valid when **billingMode** is set to **1**. If not specified, auto renewal is not enabled.
  spec.extendParam.isAutoPay
    string    Whether to deduct fees automatically.
    - **true**: Enable automatic fee deduction.
    - **false**: Do not enable automatic fee deduction.
    > This field is valid when **billingMode** is set to **1**. If not specified, auto fee deduction is not enabled.
  spec.extendParam.upgradefrom
    string    **Details**: 
    Records of how a cluster is upgraded to its current version 
    **Constraints**: 
    This field is only returned by a query API. 
    **Options**: 
    N/A 
    **Default value**: 
    N/A
  spec.supportIstio
    boolean    Whether Istio is supported.
  spec.enableMasterVolumeEncryption
    boolean    System disks and data disks of the cluster controller node are encrypted. The AES_256 encryption algorithm is used by default. CCE and Turbo cluster versions 1.25 and later are supported. After a cluster is created, it cannot be modified. After this function is enabled, disk read and write performance may be impaired.
  spec.enableDistMgt
    boolean    **Definition**
    Whether to enable support for remote clouds 
    **Constraints** 
    Only CCE Turbo clusters support this function. 
    **Range** 
    - **true**: Support for remote clouds is enabled. 
    - **false**: Support for remote clouds is not enabled. 
    
    **Default Value** 
    The default value is false.
  spec.deletionProtection
    boolean    **Definition** 
    Cluster deletion protection, which prevents the deletion of a cluster when this function is enabled 
    **Constraints** 
    N/A
    **Range** 
    - **true**: Cluster deletion protection is enabled. 
    - **false**: Cluster deletion protection is disabled. 
    
    **Default Value** 
    The default value is false.
  spec.configurationsOverride.[N].name
    string    Component name.
  spec.configurationsOverride.[N].configurations.[N].name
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
  spec.configurationsOverride.[N].configurations.[N].value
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
  spec.clusterOps.alarm.topics.[N]
    array<string>    Contact group list. Enter the SMN topic name, configure alarm contact groups, manage subscription terminals by group, and receive alarm information.
  spec.clusterOps.alarm.alarmRuleTemplateId
    string    The alarm template ID is transferred when the alarm assistant is enabled. By default, the alarm rule template in the container scenario is used.
  spec.clusterOps.alarm.promInstanceID
    string    Specifies the ID of the AOM Prometheus instance when the alarm assistant is enabled. 
    If the Prometheus plug-in is not installed or the AOM instance is not interconnected, this parameter does not need to be specified and 
    the alarm center will not create metric alarm rules.
  spec.clusterOps.alarm.promEnterpriseProjectID
    string    Enter the enterprise project ID of the AOM Prometheus instance when enabling the alarm assistant. 
    If the Prometheus plug-in is not installed or the AOM instance is not interconnected, this parameter does not need to be specified and the alarm center will not create metric alarm rules.
  spec.enableAutopilot
    boolean    **Details**: 
    Whether the cluster is a CCE Autopilot cluster 
    **Constraints**: 
    None 
    **Options**: 
    - **true**: Create a CCE Autopilot cluster. 
    - **false**: Create a CCE standard or Turbo cluster. 
    **Default value**: 
    **false**
  spec.enableAutoResizing
    boolean    **Definition** 
    Whether to enable automatic flavor upgrades for CCE standard/Turbo clusters. 
    **Constraints** 
    The automatic flavor upgrade function is restricted. Supported clusters:
    - Version: v1.27 or later 
    - Flavor: cce.s2.* supports automatic flavor upgrades. 
    
    **Range**
    - **true**: automatic flavor upgrades are enabled. 
    - **false**: automatic flavor upgrades are disabled. 
    
    **Default Value** 
    The default value is **false**.
  spec.encryptionConfig.mode
    string    **Details**: 
    Encryption mode. Either encryption using the CCE-managed key or KMS key can be configured. 
    **Constraints**: 
    None 
    **Options**: 
    - **Default**: Encryption is performed using the CCE-managed key. 
    - **KMS**: KMS encryption is used. 
    **Default value**: 
    Default
  spec.encryptionConfig.kmsKeyID
    string    **Details**: 
    KMS key ID 
    - In the API for creating a cluster, if the **mode** field is set to **Default**, there is no need to specify this field. If the **mode** field is set to **KMS**, you can specify a value for this field. If this parameter is left blank, the default KMS key is used by default. If the default key does not exist, DEW will automatically create a default key (**cce/default**) for the user. To ensure proper cluster functionality, it is important to use a valid KMS key. Refrain from deleting or disabling the key before the cluster lifecycle is complete, as this may cause exceptions. Once a key has been configured for a cluster, it cannot be modified. 
    - In the cluster query API, if the **mode** field is set to **Default**, the returned value of this field is empty. If the **mode** field is set to **KMS**, the specific key ID will be returned. 
    **Constraints**: 
    None 
    **Options**: 
    N/A 
    **Default value**: 
    N/A
  spec.certificateAuthority.data
    string    **Definition**
    Base64-encoded root certificate of a CCE cluster.
    **Constraints**
    This field is returned only when a specified cluster is obtained.
    **Options**
    N/A
    **Default value**
    N/A
  spec.secretConfig.disableDefaultAddonCredSecret
    boolean    **Definition** 
    Whether to disable the default add-on credentials (the **paas.elb** and **paas.aksk** secrets) in a cluster. The secret data is the temporary AK/SK data. Some add-ons use it as the IAM credential to access other cloud services when no custom agency is configured. 
    [For details, see [Disabling a Statically Stored Temporary Credential in a Cluster](https://support.huaweicloud.com/en-us/usermanual-cce/cce_10_1111.html).](tag:hws) 
    [For details, see [Disabling a Statically Stored Temporary Credential in a Cluster](https://support.huaweicloud.com/intl/en-us/usermanual-cce/cce_10_1111.html).](tag:hws_hk) 
    
    **Constraints** 
    These secrets can be disabled only when all add-ons that need to access cloud services in the cluster have been configured with custom agencies. 
    
    **Range** 
    - **true**: The default add-on credentials are disabled. 
    - **false**: The default add-on credentials are enabled. 
    
    **Default Value** 
    **true** for newly created clusters
  spec.secretConfig.disableNodeAgencyCredSecret
    boolean    **Definition** 
    Whether to disable the node credential (the **node-agency-cred** secret) in a cluster. The secret data is the temporary AK/SK data. The system components installed on the node use this credential by default. 
    [For details, see [Disabling a Statically Stored Temporary Credential in a Cluster](https://support.huaweicloud.com/en-us/usermanual-cce/cce_10_1111.html).](tag:hws) 
    [For details, see [Disabling a Statically Stored Temporary Credential in a Cluster](https://support.huaweicloud.com/intl/en-us/usermanual-cce/cce_10_1111.html).](tag:hws_hk) 
    
    **Constraints** Ensure that each node or node pool is configured with an agency that includes at least both the **cce:node:get** and **cce::assumeAgencyForPodIdentity** permissions. Without these permissions, disabling the secret may lead to node installation failures and runtime exceptions. 
    
    **Range** 
    - **true**: The node credential is disabled. 
    - **false**: The node credential is enabled. 
    
    **Default Value** 
    false
  spec.secretConfig.disableDefaultImagePullSecret
    boolean    **Definition** 
    Whether to disable the default image access credential (the **default-secret** secret) in a cluster. The secret data is the temporary login command for SWR, which is used to pull private images from SWR. 
    [For details, see [Disabling a Statically Stored Temporary Credential in a Cluster](https://support.huaweicloud.com/en-us/usermanual-cce/cce_10_1111.html).](tag:hws) 
    [For details, see [Disabling a Statically Stored Temporary Credential in a Cluster](https://support.huaweicloud.com/intl/en-us/usermanual-cce/cce_10_1111.html).](tag:hws_hk) 
    
    **Constraints** 
    To ensure reliable image pulls, workloads in a cluster must not use **default-secret** as the image pull credential. Instead, they should rely on password-free image pulls or a custom image pull secret. Otherwise, image pulls may fail once the default secret is disabled. 
    
    **Range** 
    - **true**: The default image access credential is disabled. 
    - **false**: The default image access credential is enabled. 
    
    **Default Value** 
    false
  status.phase
    string    Cluster status. Possible values:
    - **Available**: The cluster is running properly.
    - **Unavailable**: The cluster is exhibiting unexpected behavior. Manually delete the cluster.
    - **ScalingUp**: Nodes are being added to the cluster.
    - **ScalingDown**: The cluster is being downsized to fewer nodes.
    - **Creating**: The cluster is being created.
    - **Deleting**: The cluster is being deleted.
    - **Upgrading**: The cluster is being upgraded.
    - **Resizing**: Cluster specifications are being changed.
    - **RollingBack**: The cluster is being rolled back.
    - **RollbackFailed**: The rollback is abnormal.
    - **Empty**: The cluster has no resources.
    - **Error**: The cluster is exhibiting unexpected behavior. Try manually delete the cluster.
  status.jobID
    string    **Details**: 
    ID of the job associated with the current cluster status. It supports: 
    - ID of the associated job returned during cluster creation. You can use it to obtain the auxiliary job information for creating a cluster. 
    - ID of the associated job returned when a cluster fails to be deleted or is being deleted. If this parameter is not empty, you can use the job ID to obtain the auxiliary job information for deleting a cluster. 
    
    **Constraints**: 
    None 
    **Options**: 
    N/A 
    
    > Job information is short-lived and is only used for tracking the progress of short-term jobs. Do not use it for cluster status query or other scenarios.
  status.reason
    string    Reason of cluster state change. This parameter is returned if the cluster is not in the Available state.
  status.message
    string    Detailed information about why the cluster changes to the current state. This parameter is returned if the cluster is not in the Available state.
  status.endpoints.[N].url
    string    Access address of kube-apiserver in the cluster.
  status.endpoints.[N].type
    string    Type of the cluster access address.
    - **Internal**: address for internal network access
    - **External**: address for external network access
  status.isLocked
    boolean    The CBC resource is locked.
  status.lockScene
    string    Scenario where the CBC resource is locked.
  status.lockSource
    string    Resource locking.
  status.lockSourceId
    string    ID of the locked resource.
  status.deleteOption
    object    Whether to delete configurations. This parameter is contained only in the response to the deletion request.
  status.deleteStatus
    object    Whether to delete the status information. This parameter is contained only in the response to the deletion request.
  status.conditions.[N].type
    string    **Definition**:
      Status type
    **Constraints**:
      N/A
    **Range**:
      - "AgencyAvailable": custom agency status of the CCE cluster.
      - "ClusterCertificate": status of the CCE cluster certificate.
      - Status of the self-owned certificate of the "ClusterCustomCertificate": CCE cluster.
      - "CertificateRotation": certificate update status of the CCE cluster.
      - Update status of the self-owned certificate of the "CustomCertificateRotation": CCE cluster.
      - "OpenIDConnectProcessing": The OpenID Connect feature is being enabled for the CCE cluster.
      - Whether the OIDC feature is successfully enabled for the "OpenIDConnectProcessSuccess": CCE cluster.
      - Status of the OIDC feature that fails to be enabled for the "OpenIDConnectProcessFailed": CCE cluster.
      
      **Default Value**:
      N/A
  status.conditions.[N].status
    string    **Definition**:
      Current status of the condition
    **Constraints**:
      N/A
    **Range**:
      - "True"
      - "False"
      
      **Default Value**:
      N/A
  status.conditions.[N].lastProbeTime
    string    **Definition**:
      Time when the status was last checked
    **Constraints**:
      N/A
    **Range**:
      N/A
      **Default Value**:
      N/A
  status.conditions.[N].lastTransitTime
    string    **Definition**:
      Time when the status was last changed
    **Constraints**:
      N/A
    **Range**:
      N/A
      **Default Value**:
      N/A
  status.conditions.[N].reason
    string    **Definition**:
      Reason why the status was last changed
    **Constraints**:
      N/A
    **Range**:
      - When type is set to ClusterCertificate or ClusterCustomCertificate, the options are as follows:
      - CertificateValid: The certificate status is normal.
      - CertificateExpiringWithin180Days: The certificate validity period is less than 180 days.
      - CertificateExpiringWithin30Days: The certificate validity period is less than 30 days.
      - CertificateExpired: The certificate has expired.
      - When type is set to CertificateRotation or CustomCertificateRotation, the options are as follows:
      - RotationInProgress: The job is being updated.
      - RotationSucceeded: The update is successful.
      - RotationFailed: The update fails.
      
      **Default Value**:
      N/A
  status.conditions.[N].message
    string    **Definition**:
      Detailed description of the condition
    **Constraints**:
      N/A
    **Range**:
      N/A
      **Default Value**:
      N/A
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "apiVersion": "v3",
  "kind": "Cluster",
  "metadata": {
    "annotations": {
      "jobid": "bd42f724-87f3-11ec-b5e5-0255ac101514",
      "resourceJobId": "bce99f78-87f3-11ec-b5e5-0255ac101514"
    },
    "creationTimestamp": "2022-02-07 08:55:45.785425492 +0000 UTC",
    "name": "cluster",
    "uid": "bce956e1-87f3-11ec-b5e5-0255ac101514",
    "updateTimestamp": "2022-02-07 08:55:45.78542824 +0000 UTC"
  },
  "spec": {
    "authentication": {
      "authenticatingProxy": {},
      "mode": "rbac"
    },
    "billingMode": 0,
    "category": "CCE",
    "containerNetwork": {
      "cidr": "10.0.0.0/16",
      "cidrs": [
        {
          "cidr": "10.0.0.0/16"
        }
      ],
      "mode": "vpc-router"
    },
    "eniNetwork": {},
    "extendParam": {
      "alpha.cce/fixPoolMask": "25",
      "enterpriseProjectId": "0",
      "kubeProxyMode": "iptables",
      "orderID": ""
    },
    "flavor": "cce.s2.small",
    "hostNetwork": {
      "subnet": "ca964acf-8468-4735-8229-97940ef6c881",
      "vpc": "030bfb19-5fa7-42ad-8a0d-c0721d268867"
    },
    "kubeProxyMode": "iptables",
    "kubernetesSvcIpRange": "10.247.0.0/16",
    "platformVersion": "cce.5.0",
    "type": "VirtualMachine",
    "version": "v1.19.10-r0"
  },
  "status": {
    "jobID": "bd42f724-87f3-11ec-b5e5-0255ac101514",
    "phase": "Creating"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
