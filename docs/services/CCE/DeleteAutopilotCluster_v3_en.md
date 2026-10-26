# DeleteAutopilotCluster

This API is used to delete a cluster.
> The URL for cluster management is in the format of **https://Endpoint/uri**, where **uri** specifies the resource path for API access.

- Service: CCE (CCE)
- API Version: v3
- Request: `DELETE /autopilot/v3/projects/{{project_id}}/clusters/{{cluster_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml).
  --delete_efs
    optional    string    query    Whether to delete an SFS Turbo volume.
    Options:
    - **true** or **block** (The system starts to delete the object. If the deletion fails, subsequent processes are blocked.)
    - **try** (The system starts to delete the object. If the deletion fails, no deletion retry is performed, and subsequent processes will proceed.)
    - **false** or **skip** (The deletion is skipped. This is the default option.)
  --delete_eni
    optional    string    query    Whether to delete an ENI port (native ENI).
    Options:
    - **true** or **block**: The system starts to delete the object. If the deletion fails, subsequent processes are blocked. This is the default option.
    - **try**: The system starts to delete the object. If the deletion fails, no deletion retry is performed, and subsequent processes will proceed.
    - **false** or **skip**: The deletion is skipped.
  --delete_net
    optional    string    query    Whether to delete cluster Service or ingress resources, such as a load balancer.
    Options:
    - **true** or **block**: The system starts to delete the object. If the deletion fails, subsequent processes are blocked. This is the default option.
    - **try**: The system starts to delete the object. If the deletion fails, no deletion retry is performed, and subsequent processes will proceed.
    - **false** or **skip**: The deletion is skipped.
  --delete_obs
    optional    string    query    Whether to delete an OBS volume.
    Options:
    - **true** or **block**: The system starts to delete the object. If the deletion fails, subsequent processes are blocked.
    - **try**: The system starts to delete the object. If the deletion fails, no deletion retry is performed, and subsequent processes will proceed.
    - **false** or **skip**: The deletion is skipped. This is the default option.
  --delete_sfs30
    optional    string    query    Whether to delete an SFS 3.0 volume.
    Options:
    - **true** or **block**: The system starts to delete the object. If the deletion fails, subsequent processes are blocked.
    - **try**: The system starts to delete the object. If the deletion fails, no deletion retry is performed, and subsequent processes will proceed.
    - **false** or **skip**: The deletion is skipped. This is the default option.
  --delete_snat
    optional    string    query    **Definition**
    Whether to delete the public NAT gateway, SNAT rule, and EIP automatically configured by CCE Autopilot in the VPC where the CCE Autopilot cluster to be deleted is located.
    The description of the resources automatically configured by CCE Autopilot is one of the following. If you modify the description, the resources cannot be deleted together with the CCE Autopilot cluster.
    - Automatically created by CCE Autopilot. If all CCE Autopilot clusters in the VPC have been deleted, make sure that no cloud services are still using the VPC before manually deleting it.
    - created by cce autopilot
    
    **Constraints**
    N/A
    **Range**
    - **true**: The resources will be deleted. If there are other CCE Autopilot clusters in the same VPC, the resources cannot be deleted.
    - **false**: The resources will be retained.
    - **skip**: If the resources fail to be deleted during cluster deletion, the resource deletion is skipped. Residual resources will be billed.
    > - When you delete a cluster for the first time, the value can be **true** or **false**, but cannot be **skip**. When you retry after a cluster deletion failure, the value can be **skip**, and other values are invalid.
    > - The resources are associated with the VPC where the cluster is located.
    >   - If you choose to delete the associated resources, check whether other resources depend on them. If there are other resources, deleting the associated resources may cause service exceptions.
    >   - If you choose to skip the deletion, the associated resources will continue to be billed.
    **Default Value**
    **false**
  --delete_vpc_endpoint
    optional    string    query    **Definition**
    Whether to delete the VPC endpoints automatically created for SWR, OBS, and APM by CCE Autopilot in the VPC where the CCE Autopilot cluster to be deleted is located.
    The description of the resources automatically configured by CCE Autopilot is one of the following. If you modify the description, the resources cannot be deleted together with the CCE Autopilot cluster.
    - Automatically created by CCE Autopilot. If all CCE Autopilot clusters in the VPC have been deleted, make sure that no cloud services are still using the VPC before manually deleting it.
    - created by cce autopilot
    
    **Constraints**
    N/A
    **Range**
    - **true**: The resources will be deleted. If there are other CCE Autopilot clusters in the same VPC, the resources cannot be deleted.
    - **false**: The resources will be retained.
    - **skip**: If the resources fail to be deleted during cluster deletion, the resource deletion is skipped. Residual resources will be billed.
    > - When you delete a cluster for the first time, the value can be **true** or **false**, but cannot be **skip**. When you retry after a cluster deletion failure, the value can be **skip**, and other values are invalid.
    > - The resources are associated with the VPC where the cluster is located.
    >   - If you choose to delete the associated resources, check whether other resources depend on them. If there are other resources, deleting the associated resources may cause service exceptions.
    >   - If you choose to skip the deletion, the associated resources will continue to be billed.
    **Default Value**
    **false**
  --dry_run
    optional    boolean    query    **Definition**
    Whether to perform a trial deletion. In the trial deletion scenario, only parameter verification is performed. If there are other CCE Autopilot clusters in the same VPC, **delete_snat** or **delete_vpc_endpoint** cannot be set to **true**.
    **Constraints**
    N/A
    **Range**
    - **true**: trial deletion. In the trial deletion scenario, only parameter verification is performed. If there are other CCE Autopilot clusters in the same VPC, **delete_snat** or **delete_vpc_endpoint** cannot be set to **true**.
    - **false**: formal deletion.
    **Default Value**
    **false**
  --errorStatus
    optional    string    query    This field allows a cluster to be in the Error state if exceptions occur when the cluster is being deleted.
    If the value of **errorStatus** is null, the cluster stays in the **Deleting** state, not **Error**.
  --lts_reclaim_policy
    optional    string    query    Whether to delete an LTS resource, such as a log group or a log stream.
    Options:
    - **Delete_Log_Group**: The system starts to delete a log group. If the deletion fails, no deletion retry is performed, and subsequent processes will proceed.
    - **Delete_Master_Log_Stream**: The system starts to delete a master log stream. If the deletion fails, no deletion retry is performed, and subsequent processes will proceed. This is the default option.
    - **Retain**: The deletion is skipped.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCE DeleteAutopilotCluster/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCE DeleteAutopilotCluster/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "delete_efs": "value",
    "delete_eni": "value",
    "delete_net": "value",
    "delete_obs": "value",
    "delete_sfs30": "value",
    "delete_snat": "value",
    "delete_vpc_endpoint": "value",
    "dry_run": true,
    "errorStatus": "value",
    "lts_reclaim_policy": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CCE DeleteAutopilotCluster/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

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

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "v3",
  "kind": "Cluster",
  "metadata": {
    "alias": "test-cluster",
    "annotations": {
      "enableAutopilot": "true"
    },
    "creationTimestamp": "2024-06-04 12:47:50.886502 +0000 UTC",
    "labels": {
      "FeatureGates": "arpOptimization,elbv3,xGPU"
    },
    "name": "test-cluster",
    "uid": "a736db34-2270-11ef-a160-0255ac100100",
    "updateTimestamp": "2024-06-04 13:24:08.809147153 +0000 UTC"
  },
  "spec": {
    "authentication": {
      "mode": "rbac"
    },
    "az": "cn-north-7c",
    "billingMode": 0,
    "category": "Turbo",
    "containerNetwork": {
      "mode": "eni"
    },
    "eniNetwork": {
      "subnets": [
        {
          "subnetID": "186f9322-50c5-4e5a-91e3-47da86959afc"
        }
      ]
    },
    "extendParam": {
      "upgradefrom": ""
    },
    "flavor": "cce.autopilot.cluster",
    "hostNetwork": {
      "subnet": "3b18c2d5-b352-4f59-b421-c2d2d48a1333",
      "vpc": "c6549063-d459-4ae1-9550-b5fec6741b0f"
    },
    "kubeProxyMode": "iptables",
    "kubernetesSvcIpRange": "172.16.0.0/16",
    "platformVersion": "cce.4.0",
    "serviceNetwork": {
      "IPv4CIDR": "172.16.0.0/16"
    },
    "type": "VirtualMachine",
    "version": "v1.28"
  },
  "status": {
    "deleteOption": {
      "delete_eni": "delete-block",
      "delete_net": "delete-block"
    },
    "deleteStatus": {
      "added": 6,
      "current_total": 53,
      "deleted": 0,
      "previous_total": 47,
      "updated": 47
    },
    "endpoints": [
      {
        "type": "Internal",
        "url": "https://a736db34-2270-11ef-a160-0255ac100100.cluster.cce.cn-north-7.myhuaweicloud.com:5443"
      }
    ],
    "jobID": "ba0c981e-2275-11ef-b73b-0255ac100103",
    "phase": "Available"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
