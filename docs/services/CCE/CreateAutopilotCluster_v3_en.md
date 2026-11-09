# CreateAutopilotCluster

This API is used to create an empty cluster, which has only master nodes but no worker nodes.


>   - The URL for cluster management is in the format of **https://Endpoint/uri**, where **uri** specifies the resource path for API access.

- Service: CCE (CCE)
- API Version: v3
- Request: `POST /autopilot/v3/projects/{{project_id}}/clusters`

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
    
    Enter 4 to 128 characters starting with a lowercase letter and not ending with a hyphen (-). Only lowercase letters, digits, and hyphens (-) are allowed.
  --spec.containerNetwork.mode
    required    string    body    Container network type
    - **eni***: specifies the Cloud Native 2.0 network model. This model has integrated cloud native elastic network interfaces (ENIs), uses VPC CIDR blocks to allocate container IP addresses, and supports ELB passthrough networking for high network performance. Use this model when creating a cluster.
  --spec.eniNetwork.subnets.[N].subnetID
    required    string    body    Specifies the IPv4 subnet ID of the subnet used to create control nodes and containers. (IPv6 is not supported.) To obtain the subnet ID, use either of the following methods:
    
    - Method 1: Log in to the VPC console and click a subnet in the VPC. On the subnet details page, search for the IPv4 subnet ID.
    - Method 2: Use the VPC API for obtaining subnets.
    [For details, see [Querying Subnets](https://support.huaweicloud.com/en-us/api-vpc/vpc_subnet01_0003.html).](tag:hws)
    [For details, see [Querying Subnets](https://support.huaweicloud.com/intl/en-us/api-vpc/vpc_subnet01_0003.html).](tag:hws_hk)
  --spec.flavor
    required    string    body    Cluster specifications: **cce.autopilot.cluster**
  --spec.hostNetwork.subnet
    required    string    body    Network ID of the subnet used to create a master node. Obtain the value using either of the following methods:
    
    - Method 1: Log in to the VPC console and click the target subnet on the **Subnets** page. You can view the network ID on the displayed page.
    - Method 2: Use the VPC API to obtain subnets.
      [For details, see [Querying Subnets](https://support.huaweicloud.com/en-us/api-vpc/vpc_subnet01_0003.html).](tag:hws)
      [For details, see [Querying Subnets](https://support.huaweicloud.com/intl/en-us/api-vpc/vpc_subnet01_0003.html).](tag:hws_hk)
  --spec.hostNetwork.vpc
    required    string    body    ID of the VPC used to create a master node.
    
    Obtain the value using either of the following methods:
    - Method 1: Log in to the VPC console and view the VPC ID on the VPC details page.
    - Method 2: Use the VPC API.
      [For details, see [Querying VPCs](https://support.huaweicloud.com/en-us/api-vpc/vpc_api01_0003.html).](tag:hws)
      [For details, see [Querying VPCs](https://support.huaweicloud.com/intl/en-us/api-vpc/vpc_api01_0003.html).](tag:hws_hk)
  --metadata.alias
    optional    string    body    **Definition**
    Alias of a cluster name displayed on the CCE console. The alias can be changed.
    **Constraints**
    A cluster alias must be unique. In the response body for creating a cluster or other response bodies, if the cluster alias is not configured, no value will be returned.
    **Range**
    Enter 4 to 128 characters. Start with a letter and not start or end with a hyphen (-). Only digits, letters, and hyphens (-) are allowed.
    If this parameter is left empty, the cluster alias is the same as the cluster name.
    **Default Value**
    N/A
  --metadata.annotations.{*}
    optional    string    body    Cluster annotations in the format of key-value pairs.
    
    ```
    "annotations": {
       "key1" : "value1",
       "key2" : "value2"
    }
    ```
    
    >    - Annotations are not used to label or select objects. The metadata in annotations may be small or large, structured or unstructured, and may include characters that are not allowed in labels.
    >    - This field is not stored in the database and is used only to specify the add-ons to be installed in the cluster.
  --metadata.creationTimestamp
    optional    string    body    Time when a cluster was created
  --metadata.labels.{*}
    optional    string    body    Cluster labels in the format of key-value pairs.
    
    >  The value of this field is automatically generated by the system and is used by the frontend to identify the features supported by a cluster during the upgrade. Customized values are invalid.
  --metadata.uid
    optional    string    body    Cluster ID, which uniquely identifies a resource. The value is automatically generated after the object is created. A custom value will not take effect. When you create a yearly/monthly cluster, no cluster ID will be returned in the response body.
  --metadata.updateTimestamp
    optional    string    body    Time when a cluster was updated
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
  --spec.authentication.mode
    optional    string    body    Cluster authentication mode. The default value is **rbac**.
  --spec.az
    optional    string    body    AZ. This field is returned only for a query.
    
    [For details about AZs supported by CCE, see [Regions and Endpoints](https://console.huaweicloud.com/en-us/apiexplorer/#/endpoint/CCE).](tag:hws)
    
    [For details about AZs supported by CCE, see [Regions and Endpoints](https://console-intl.huaweicloud.com/en-us/apiexplorer/#/endpoint/CCE).](tag:hws_hk)
  --spec.billingMode
    optional    integer    body    Cluster billing mode
    - **0**: pay-per-use
    
    This parameter defaults to **pay-per-use**.
  --spec.category
    optional    string    body    Cluster type. Only Turbo is supported.
  --spec.clusterTags.[N].key
    optional    string    body    Key.
    - Cannot be null. Max characters: 128.
    - Use letters, digits, and spaces in UTF-8 format.
    - Can contain the following special characters: **_.:/=+-@**.
    - Cannot start with **\_sys\_**.
  --spec.clusterTags.[N].value
    optional    string    body    Value.
    - Can be null but not the default. Max characters: 255.
    - Use letters, digits, and spaces in UTF-8 format.
    - Can contain the following special characters: **_.:/=+-@**.
  --spec.configurationsOverride.[N].configurations.[N].name
    optional    string    body    Component configuration item name
  --spec.configurationsOverride.[N].configurations.[N].value
    optional    object    body    Component configuration item value
  --spec.configurationsOverride.[N].name
    optional    string    body    Component name
  --spec.customSan.[N]
    optional    array<string>    body    The custom SAN field in the API server certificate of a cluster. It complies with the format specifications defined by the SSL standard X509. It is not supported by CCE Autopilot clusters.
    
    1. Duplicate names are not allowed.
    2. The format must comply with the IP address and domain name formats.
    
    Example:
    ```
    SAN 1: DNS Name=example.com
    SAN 2: DNS Name=www.example.com
    SAN 3: DNS Name=example.net
    SAN 4: IP Address=93.184.216.34
    ```
  --spec.description
    optional    string    body    Cluster description, for example, which purpose the cluster is intended to serve. By default, this parameter is left blank. To modify cluster description after a cluster is created, call the [API for updating a specified cluster](UpdateAutopilotCluster.xml) or go to the cluster details page on the CCE console. Only UTF-8 encoding is supported.
  --spec.enableAutopilot
    optional    boolean    body    Whether the cluster is a CCE Autopilot cluster
  --spec.enableSWRImageAccess
    optional    boolean    body    Whether a cluster is interconnected with SWR. This parameter is used and returned only by the Autopilot cluster creation API. To ensure that your cluster nodes can pull images from SWR, the existing SWR and OBS endpoints in the selected VPC are used by default. If not, new SWR and OBS endpoints will be automatically created.
  --spec.enableSnat
    optional    boolean    body    Whether SNAT is configured for a cluster. This parameter is used and returned only by the Autopilot cluster creation API. After this function is enabled, the cluster can access the Internet through a NAT gateway. By default, the existing NAT gateway in the selected VPC is used. Otherwise, the system automatically creates a NAT gateway of the default specifications, binds an EIP to the NAT gateway, and configures SNAT rules.
  --spec.extendParam.enterpriseProjectId
    optional    string    body    ID of the enterprise project that a cluster belongs to
    >   - An enterprise project can be configured only after the enterprise project function is enabled.
  --spec.extendParam.upgradefrom
    optional    string    body    Records of how a cluster is upgraded to its current version
  --spec.ipv6enable
    optional    boolean    body    Whether a cluster uses the IPv6 mode. This parameter is not supported by CCE Autopilot clusters.
  --spec.kubeProxyMode
    optional    string    body    Service forwarding mode.
    
    - **iptables**: Traditional kube-proxy uses iptables rules to implement Service load balancing. In this mode, too many iptables rules will be generated when many Services are deployed. In addition, non-incremental updates will cause latency and even tangible performance issues in the case of service traffic spikes.
    
    > **iptables** is used by default.
  --spec.kubernetesSvcIpRange
    optional    string    body    Service CIDR blocks which the **kubernetes clusterIP** must fall within. If this parameter is not specified during cluster creation, the default value **10.247.0.0/16** is used. This parameter is being deprecated, so you can use **serviceNetwork** instead. The new field contains the IPv4 CIDR blocks.
  --spec.platformVersion
    optional    string    body    CCE cluster platform version, which is an internal version under the cluster version (**version**). Platform versions are used to trace iterations in a major cluster version. They are unique within a major cluster version and recounted when the major cluster version changes. This parameter cannot be customized, and when you create a cluster, the latest corresponding platform version is selected automatically.
    
    The format of **platformVersion** is **cce.X.Y**.
    - **X**: internal feature version, which indicates changes in features, patches, or OS support in the cluster version. The value starts from **1** and increases monotonically.
    - **Y**: patch version of an internal feature version. It is used only for software package update after the feature version is released. No other modification is involved. The value starts from **0** and increases monotonically.
  --spec.serviceNetwork.IPv4CIDR
    optional    string    body    Value range of the Kubernetes clusterIP IPv4 CIDR block. If this parameter is not specified during cluster creation, the default value **10.247.0.0/16** is used.
  --spec.type
    optional    string    body    Master node architecture.
    
    - **VirtualMachine**: The master node is an x86 server.
  --spec.version
    optional    string    body    Version of a cluster, which mirrors the baseline version of the Kubernetes community. The latest version is recommended.
    
    You can create clusters of the latest three versions on the CCE console. To learn which cluster versions are available, log in to the CCE console, create a cluster, and check supported cluster versions.
    You can call APIs to create clusters of other versions. However, these cluster versions will be gradually terminated. For details about the support policy, see the CCE announcement.
    
    >    - If not specified, a cluster of the latest version will be created.
  --status.deleteOption
    optional    object    body    Status of the configuration to be deleted. This parameter is contained only in the response to the deletion request.
  --status.deleteStatus
    optional    object    body    Information of the status to be deleted. This parameter is contained only in the response to the deletion request.
  --status.endpoints.[N].type
    optional    string    body    Type of the cluster access address
    - **Internal**: address for internal network access
    - **External**: address for external network access
  --status.endpoints.[N].url
    optional    string    body    Access address of kube-apiserver in a cluster
  --status.isLocked
    optional    boolean    body    CBC resource locked
  --status.jobID
    optional    string    body    ID of the job associated with the current cluster status.
    
    Options:
    
    - ID of the associated job returned when creating a cluster. You can use it to obtain the auxiliary jobs for creating a cluster.
    - ID of the associated task returned when a cluster fails to be deleted or is being deleted. If this parameter is not empty, you can use the job ID to obtain the auxiliary jobs for deleting a cluster.
    > Jobs are short-lived. Do not use job information in scenarios such as cluster status determination.
  --status.lockScene
    optional    string    body    Scenario where the CBC resource is locked
  --status.lockSource
    optional    string    body    Resource locked
  --status.lockSourceId
    optional    string    body    ID of a locked resource
  --status.message
    optional    string    body    Detailed information about why a cluster changes to the current state. This parameter is returned if the cluster is not in the **Available** state.
  --status.phase
    optional    string    body    Cluster status. Options:
    - **Available**: The cluster is running properly.
    - **Unavailable**: The cluster is exhibiting unexpected behavior and needs to be manually deleted.
    - **ScalingUp**: Nodes are being added to the cluster.
    - **ScalingDown**: The cluster is being downsized to fewer nodes.
    - **Creating**: The cluster is being created.
    - **Deleting**: The cluster is being deleted.
    - **Upgrading**: The cluster is being upgraded.
    - **Resizing**: Cluster specifications are being changed.
    - **ResizeFailed**: Cluster specification changing is abnormal.
    - **RollingBack**: The cluster is being rolled back.
    - **RollbackFailed**: The cluster rollback is abnormal.
    - **Hibernating**: The cluster is being hibernated.
    - **Hibernation**: The cluster is in hibernation.
    - **Freezing**: The cluster is being frozen.
    - **Frozen**: The cluster has been frozen.
    - **UnFreezing**: The cluster is being unfrozen.
    - **Awaking**: The cluster is being woken up from hibernation.
    - **Empty**: The cluster does not have any resources. This field has been deprecated.
    - **Error**: Resources in the cluster are abnormal. You can manually delete the cluster.
  --status.reason
    optional    string    body    Why a cluster changes to the current state. This parameter is returned if the cluster is not in the **Available** state.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCE CreateAutopilotCluster/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCE CreateAutopilotCluster/v3 --skeleton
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
      "uid": "string",
      "updateTimestamp": "string"
    },
    "spec": {
      "agencyName": "string",
      "authentication": {
        "mode": "string"
      },
      "az": "string",
      "billingMode": 0,
      "category": "Turbo",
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
        "mode": "eni"
      },
      "customSan": [
        {}
      ],
      "description": "string",
      "enableAutopilot": true,
      "enableSWRImageAccess": true,
      "enableSnat": true,
      "eniNetwork": {
        "subnets": [
          {
            "subnetID": "string"
          }
        ]
      },
      "extendParam": {
        "enterpriseProjectId": "string",
        "upgradefrom": "string"
      },
      "flavor": "string",
      "hostNetwork": {
        "subnet": "string",
        "vpc": "string"
      },
      "ipv6enable": true,
      "kubeProxyMode": "iptables",
      "kubernetesSvcIpRange": "string",
      "platformVersion": "string",
      "serviceNetwork": {
        "IPv4CIDR": "string"
      },
      "type": "VirtualMachine",
      "version": "string"
    },
    "status": {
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
hcloud CCE CreateAutopilotCluster/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
    
    Enter 4 to 128 characters starting with a lowercase letter and not ending with a hyphen (-). Only lowercase letters, digits, and hyphens (-) are allowed.
  metadata.uid
    string    Cluster ID, which uniquely identifies a resource. The value is automatically generated after the object is created. A custom value will not take effect. When you create a yearly/monthly cluster, no cluster ID will be returned in the response body.
  metadata.alias
    string    **Definition**
    Alias of a cluster name displayed on the CCE console. The alias can be changed.
    **Constraints**
    A cluster alias must be unique. In the response body for creating a cluster or other response bodies, if the cluster alias is not configured, no value will be returned.
    **Range**
    Enter 4 to 128 characters. Start with a letter and not start or end with a hyphen (-). Only digits, letters, and hyphens (-) are allowed.
    If this parameter is left empty, the cluster alias is the same as the cluster name.
    **Default Value**
    N/A
  metadata.annotations.{*}
    string    Cluster annotations in the format of key-value pairs.
    
    ```
    "annotations": {
       "key1" : "value1",
       "key2" : "value2"
    }
    ```
    
    >    - Annotations are not used to label or select objects. The metadata in annotations may be small or large, structured or unstructured, and may include characters that are not allowed in labels.
    >    - This field is not stored in the database and is used only to specify the add-ons to be installed in the cluster.
  metadata.labels.{*}
    string    Cluster labels in the format of key-value pairs.
    
    >  The value of this field is automatically generated by the system and is used by the frontend to identify the features supported by a cluster during the upgrade. Customized values are invalid.
  metadata.creationTimestamp
    string    Time when a cluster was created
  metadata.updateTimestamp
    string    Time when a cluster was updated
  spec.category
    string    Cluster type. Only Turbo is supported.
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
    string    Master node architecture.
    
    - **VirtualMachine**: The master node is an x86 server.
  spec.flavor
    string    Cluster specifications: **cce.autopilot.cluster**
  spec.version
    string    Version of a cluster, which mirrors the baseline version of the Kubernetes community. The latest version is recommended.
    
    You can create clusters of the latest three versions on the CCE console. To learn which cluster versions are available, log in to the CCE console, create a cluster, and check supported cluster versions.
    You can call APIs to create clusters of other versions. However, these cluster versions will be gradually terminated. For details about the support policy, see the CCE announcement.
    
    >    - If not specified, a cluster of the latest version will be created.
  spec.platformVersion
    string    CCE cluster platform version, which is an internal version under the cluster version (**version**). Platform versions are used to trace iterations in a major cluster version. They are unique within a major cluster version and recounted when the major cluster version changes. This parameter cannot be customized, and when you create a cluster, the latest corresponding platform version is selected automatically.
    
    The format of **platformVersion** is **cce.X.Y**.
    - **X**: internal feature version, which indicates changes in features, patches, or OS support in the cluster version. The value starts from **1** and increases monotonically.
    - **Y**: patch version of an internal feature version. It is used only for software package update after the feature version is released. No other modification is involved. The value starts from **0** and increases monotonically.
  spec.description
    string    Cluster description, for example, which purpose the cluster is intended to serve. By default, this parameter is left blank. To modify cluster description after a cluster is created, call the [API for updating a specified cluster](UpdateAutopilotCluster.xml) or go to the cluster details page on the CCE console. Only UTF-8 encoding is supported.
  spec.customSan.[N]
    array<string>    The custom SAN field in the API server certificate of a cluster. It complies with the format specifications defined by the SSL standard X509. It is not supported by CCE Autopilot clusters.
    
    1. Duplicate names are not allowed.
    2. The format must comply with the IP address and domain name formats.
    
    Example:
    ```
    SAN 1: DNS Name=example.com
    SAN 2: DNS Name=www.example.com
    SAN 3: DNS Name=example.net
    SAN 4: IP Address=93.184.216.34
    ```
  spec.enableSnat
    boolean    Whether SNAT is configured for a cluster. This parameter is used and returned only by the Autopilot cluster creation API. After this function is enabled, the cluster can access the Internet through a NAT gateway. By default, the existing NAT gateway in the selected VPC is used. Otherwise, the system automatically creates a NAT gateway of the default specifications, binds an EIP to the NAT gateway, and configures SNAT rules.
  spec.enableSWRImageAccess
    boolean    Whether a cluster is interconnected with SWR. This parameter is used and returned only by the Autopilot cluster creation API. To ensure that your cluster nodes can pull images from SWR, the existing SWR and OBS endpoints in the selected VPC are used by default. If not, new SWR and OBS endpoints will be automatically created.
  spec.enableAutopilot
    boolean    Whether the cluster is a CCE Autopilot cluster
  spec.ipv6enable
    boolean    Whether a cluster uses the IPv6 mode. This parameter is not supported by CCE Autopilot clusters.
  spec.hostNetwork.vpc
    string    ID of the VPC used to create a master node.
    
    Obtain the value using either of the following methods:
    - Method 1: Log in to the VPC console and view the VPC ID on the VPC details page.
    - Method 2: Use the VPC API.
      [For details, see [Querying VPCs](https://support.huaweicloud.com/en-us/api-vpc/vpc_api01_0003.html).](tag:hws)
      [For details, see [Querying VPCs](https://support.huaweicloud.com/intl/en-us/api-vpc/vpc_api01_0003.html).](tag:hws_hk)
  spec.hostNetwork.subnet
    string    Network ID of the subnet used to create a master node. Obtain the value using either of the following methods:
    
    - Method 1: Log in to the VPC console and click the target subnet on the **Subnets** page. You can view the network ID on the displayed page.
    - Method 2: Use the VPC API to obtain subnets.
      [For details, see [Querying Subnets](https://support.huaweicloud.com/en-us/api-vpc/vpc_subnet01_0003.html).](tag:hws)
      [For details, see [Querying Subnets](https://support.huaweicloud.com/intl/en-us/api-vpc/vpc_subnet01_0003.html).](tag:hws_hk)
  spec.containerNetwork.mode
    string    Container network type
    - **eni***: specifies the Cloud Native 2.0 network model. This model has integrated cloud native elastic network interfaces (ENIs), uses VPC CIDR blocks to allocate container IP addresses, and supports ELB passthrough networking for high network performance. Use this model when creating a cluster.
  spec.eniNetwork.subnets.[N].subnetID
    string    Specifies the IPv4 subnet ID of the subnet used to create control nodes and containers. (IPv6 is not supported.) To obtain the subnet ID, use either of the following methods:
    
    - Method 1: Log in to the VPC console and click a subnet in the VPC. On the subnet details page, search for the IPv4 subnet ID.
    - Method 2: Use the VPC API for obtaining subnets.
    [For details, see [Querying Subnets](https://support.huaweicloud.com/en-us/api-vpc/vpc_subnet01_0003.html).](tag:hws)
    [For details, see [Querying Subnets](https://support.huaweicloud.com/intl/en-us/api-vpc/vpc_subnet01_0003.html).](tag:hws_hk)
  spec.serviceNetwork.IPv4CIDR
    string    Value range of the Kubernetes clusterIP IPv4 CIDR block. If this parameter is not specified during cluster creation, the default value **10.247.0.0/16** is used.
  spec.authentication.mode
    string    Cluster authentication mode. The default value is **rbac**.
  spec.billingMode
    integer    Cluster billing mode
    - **0**: pay-per-use
    
    This parameter defaults to **pay-per-use**.
  spec.kubernetesSvcIpRange
    string    Service CIDR blocks which the **kubernetes clusterIP** must fall within. If this parameter is not specified during cluster creation, the default value **10.247.0.0/16** is used. This parameter is being deprecated, so you can use **serviceNetwork** instead. The new field contains the IPv4 CIDR blocks.
  spec.clusterTags.[N].key
    string    Key.
    - Cannot be null. Max characters: 128.
    - Use letters, digits, and spaces in UTF-8 format.
    - Can contain the following special characters: **_.:/=+-@**.
    - Cannot start with **\_sys\_**.
  spec.clusterTags.[N].value
    string    Value.
    - Can be null but not the default. Max characters: 255.
    - Use letters, digits, and spaces in UTF-8 format.
    - Can contain the following special characters: **_.:/=+-@**.
  spec.kubeProxyMode
    string    Service forwarding mode.
    
    - **iptables**: Traditional kube-proxy uses iptables rules to implement Service load balancing. In this mode, too many iptables rules will be generated when many Services are deployed. In addition, non-incremental updates will cause latency and even tangible performance issues in the case of service traffic spikes.
    
    > **iptables** is used by default.
  spec.az
    string    AZ. This field is returned only for a query.
    
    [For details about AZs supported by CCE, see [Regions and Endpoints](https://console.huaweicloud.com/en-us/apiexplorer/#/endpoint/CCE).](tag:hws)
    
    [For details about AZs supported by CCE, see [Regions and Endpoints](https://console-intl.huaweicloud.com/en-us/apiexplorer/#/endpoint/CCE).](tag:hws_hk)
  spec.extendParam.enterpriseProjectId
    string    ID of the enterprise project that a cluster belongs to
    >   - An enterprise project can be configured only after the enterprise project function is enabled.
  spec.extendParam.upgradefrom
    string    Records of how a cluster is upgraded to its current version
  spec.configurationsOverride.[N].name
    string    Component name
  spec.configurationsOverride.[N].configurations.[N].name
    string    Component configuration item name
  spec.configurationsOverride.[N].configurations.[N].value
    object    Component configuration item value
  status.phase
    string    Cluster status. Options:
    - **Available**: The cluster is running properly.
    - **Unavailable**: The cluster is exhibiting unexpected behavior and needs to be manually deleted.
    - **ScalingUp**: Nodes are being added to the cluster.
    - **ScalingDown**: The cluster is being downsized to fewer nodes.
    - **Creating**: The cluster is being created.
    - **Deleting**: The cluster is being deleted.
    - **Upgrading**: The cluster is being upgraded.
    - **Resizing**: Cluster specifications are being changed.
    - **ResizeFailed**: Cluster specification changing is abnormal.
    - **RollingBack**: The cluster is being rolled back.
    - **RollbackFailed**: The cluster rollback is abnormal.
    - **Hibernating**: The cluster is being hibernated.
    - **Hibernation**: The cluster is in hibernation.
    - **Freezing**: The cluster is being frozen.
    - **Frozen**: The cluster has been frozen.
    - **UnFreezing**: The cluster is being unfrozen.
    - **Awaking**: The cluster is being woken up from hibernation.
    - **Empty**: The cluster does not have any resources. This field has been deprecated.
    - **Error**: Resources in the cluster are abnormal. You can manually delete the cluster.
  status.jobID
    string    ID of the job associated with the current cluster status.
    
    Options:
    
    - ID of the associated job returned when creating a cluster. You can use it to obtain the auxiliary jobs for creating a cluster.
    - ID of the associated task returned when a cluster fails to be deleted or is being deleted. If this parameter is not empty, you can use the job ID to obtain the auxiliary jobs for deleting a cluster.
    > Jobs are short-lived. Do not use job information in scenarios such as cluster status determination.
  status.reason
    string    Why a cluster changes to the current state. This parameter is returned if the cluster is not in the **Available** state.
  status.message
    string    Detailed information about why a cluster changes to the current state. This parameter is returned if the cluster is not in the **Available** state.
  status.endpoints.[N].url
    string    Access address of kube-apiserver in a cluster
  status.endpoints.[N].type
    string    Type of the cluster access address
    - **Internal**: address for internal network access
    - **External**: address for external network access
  status.isLocked
    boolean    CBC resource locked
  status.lockScene
    string    Scenario where the CBC resource is locked
  status.lockSource
    string    Resource locked
  status.lockSourceId
    string    ID of a locked resource
  status.deleteOption
    object    Status of the configuration to be deleted. This parameter is contained only in the response to the deletion request.
  status.deleteStatus
    object    Information of the status to be deleted. This parameter is contained only in the response to the deletion request.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "apiVersion": "v3",
  "kind": "Cluster",
  "metadata": {
    "annotations": {
      "jobid": "e1c49157-2270-11ef-a160-0255ac100100",
      "resourceJobId": "e18fa26f-2270-11ef-a160-0255ac100100"
    },
    "creationTimestamp": "2024-06-04 12:49:28.773718231 +0000 UTC",
    "name": "test-cluster-autopilot",
    "uid": "e18f8b25-2270-11ef-a160-0255ac100100",
    "updateTimestamp": "2024-06-04 12:49:28.773718305 +0000 UTC"
  },
  "spec": {
    "authentication": {
      "mode": "rbac"
    },
    "billingMode": 0,
    "category": "Turbo",
    "containerNetwork": {
      "mode": "eni"
    },
    "enableSWRImageAccess": true,
    "enableSnat": true,
    "eniNetwork": {
      "subnets": [
        {
          "subnetID": "186f9322-50c5-4e5a-91e3-47da86959afc"
        }
      ]
    },
    "extendParam": {
      "enterpriseProjectId": "0"
    },
    "flavor": "cce.autopilot.cluster",
    "hostNetwork": {
      "subnet": "3b18c2d5-b352-4f59-b421-c2d2d48a1333",
      "vpc": "c6549063-d459-4ae1-9550-b5fec6741b0f"
    },
    "kubeProxyMode": "iptables",
    "kubernetesSvcIpRange": "10.247.0.0/16",
    "platformVersion": "cce.4.0",
    "serviceNetwork": {
      "IPv4CIDR": "10.247.0.0/16"
    },
    "type": "VirtualMachine",
    "version": "v1.28"
  },
  "status": {
    "jobID": "e1c49157-2270-11ef-a160-0255ac100100",
    "phase": "Creating"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
