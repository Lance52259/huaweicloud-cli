# ListManagedClusters

This API is used to query CCE cluster list.

- Service: UCS (UCS)
- API Version: v1
- Request: `GET /v1/managedclusters`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --limit
    optional    integer    query    The number of records allowed on each page when the list is queried by page. The default value is **-1**.
  --offset
    optional    integer    query    Start offset when the list is queried by page. The default value is **0**.
  --unimported
    optional    boolean    query    Whether CCE clusters have been imported to UCS
```

## Examples

```bash
hcloud UCS ListManagedClusters --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].kind
    string    API type. The value is fixed at **Cluster** and cannot be changed.
  [N].apiVersion
    string    API version. The value is fixed at **v1** and cannot be changed.
  [N].metadata.uid
    string    Resource ID
  [N].metadata.name
    string    Resource name
  [N].metadata.generateName
    string    If no name is provided, the server uses the prefix to generate a unique name.
  [N].metadata.namespace
    string    Namespace
  [N].metadata.labels.{*}
    string    Label
  [N].metadata.annotations.{*}
    string    Annotation
  [N].metadata.creationTimestamp
    string    Creation time
  [N].metadata.updateTimestamp
    string    Update time
  [N].metadata.resourceVersion
    string    Internal version of a resource
  [N].metadata.generation
    string    Generation of the desired resource state
  [N].metadata.managedFields.[N].manager
    string    Manager name
  [N].metadata.managedFields.[N].operation
    string    Operation type that causes this entry being created. The value can only be **Apply** or **Update**.
  [N].metadata.managedFields.[N].apiVersion
    string    Resource API version used by a manager for defining fields
  [N].metadata.managedFields.[N].time
    string    Timestamp when this entry was created or last updated
  [N].metadata.managedFields.[N].fieldsType
    string    Field structure format. The value is fixed at "FieldsV1".
  [N].metadata.managedFields.[N].fieldsV1
    object    Information about the managed fields
  [N].metadata.ownerReferences.[N].apiVersion
    string    API version of the referent
  [N].metadata.ownerReferences.[N].kind
    string    Type of the referent
  [N].metadata.ownerReferences.[N].name
    string    Name of the referent
  [N].metadata.ownerReferences.[N].uid
    string    UID of the referent
  [N].metadata.ownerReferences.[N].controller
    boolean    If the value is **true**, this reference points to the controller that manages the resource.
  [N].metadata.ownerReferences.[N].blockOwnerDeletion
    boolean    If the value is **true** and the owner has a finalizer named **foregroundDeletion**, the owner cannot be deleted until this reference is removed.
  [N].spec.syncMode
    string    Synchronization mode between the cluster and the Karmada control plane
  [N].spec.clusterGroupID
    string    Fleet ID
  [N].spec.manageType
    string    Cluster type.
    
    - **grouped**: clusters added to a fleet
    - **discrete**: clusters not in any fleet
  [N].spec.ruleNamespaces.[N].rules.[N].ruleID
    string    Permission policy ID
  [N].spec.ruleNamespaces.[N].rules.[N].ruleName
    string    Permission policy name
  [N].spec.ruleNamespaces.[N].namespaces.[N]
    array<string>    Namespace list
  [N].spec.apiEndpoint
    string    API server address
  [N].spec.secretRef.namespace
    string    Resource namespace
  [N].spec.secretRef.name
    string    Resource name
  [N].spec.insecureSkipTLSVerification
    boolean    Whether to skip HTTPS verification
  [N].spec.proxyURL
    string    Proxy URL
  [N].spec.provider
    string    Provider
  [N].spec.type
    string    Type
  [N].spec.category
    string    Category
  [N].spec.enableDistMgt
    boolean    Whether CCE Turbo clusters can manage edge infrastructure
  [N].spec.region
    string    Region
  [N].spec.country
    string    Country
  [N].spec.city
    string    City
  [N].spec.projectID
    string    Project ID
  [N].spec.projectName
    string    Project name
  [N].spec.zone
    string    Region
  [N].spec.taints.[N].key
    string    Key
  [N].spec.taints.[N].value
    string    Value
  [N].spec.taints.[N].effect
    string    Effect information
  [N].spec.taints.[N].timeadded
    string    Timestamp information
  [N].spec.IsDownloadedCert
    boolean    Whether the certificate has been downloaded
  [N].spec.policyId
    string    Policy ID
  [N].spec.operatorNamespace
    string    Domain ID of the cluster
  [N].spec.connectProxyEndpoints.[N].type
    string    Currently, only **VPCEP** is supported.
  [N].spec.connectProxyEndpoints.[N].name
    string    Resource name. When **type** is set to **VPCEP**, the value is the VPCEP service name.
  [N].spec.connectProxyEndpoints.[N].id
    string    Resource ID. When **type** is set to **VPCEP**, the value is the VPCEP service ID.
  [N].spec.connectProxyEndpoints.[N].region
    string    Region where the resource is located
  [N].status.kubernetesVersion
    string    Kubernetes version
  [N].status.conditions.[N].type
    string    Status type
  [N].status.conditions.[N].status
    string    Status
  [N].status.conditions.[N].observedgeneration
    integer    Version of a status object
  [N].status.conditions.[N].lastTransitionTime
    string    Last status update time
  [N].status.conditions.[N].reason
    string    Cause of status
  [N].status.conditions.[N].message
    string    Status information
  [N].status.nodeSummary.totalNum
    integer    Number of all nodes in a cluster
  [N].status.nodeSummary.readyNum
    integer    Number of ready nodes in a cluster
  [N].status.resourceSummary.allocatable.{*}
    object    Allocable resources
  [N].status.resourceSummary.allocating.{*}
    object    Resources in allocation
  [N].status.resourceSummary.allocated.{*}
    object    Allocated resources
  [N].status.resourceSummary.capacity.{*}
    object    Total resources
  [N].status.endpoints
    object    Endpoint
  [N].status.phase
    string    Phase information
  [N].status.reason
    string    Reason of the last change
  [N].status.message
    string    Details about the last state transition
  [N].status.arrearFreeze
    string    Frozen due to arrears
  [N].status.policeFreeze
    string    Frozen for legal reasons
  [N].status.apiEnablements.[N].groupVersion
    string    Resource group version
  [N].status.apiEnablements.[N].resources.[N].name
    string    Resource name
  [N].status.apiEnablements.[N].resources.[N].kind
    string    Resource category
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "apiVersion": "v1",
    "kind": "Cluster",
    "metadata": {
      "creationTimestamp": "2023-11-07T13:34:15Z",
      "labels": {
        "FeatureGates": "elbv3,SupportClientCertificateRevocation,xGPU"
      },
      "name": "cluster-test",
      "uid": "57ef11e7-7d72-11ee-a590-0255ac100b05"
    },
    "spec": {
      "IsDownloadedCert": false,
      "apiEndpoint": "https://cce-internal.cn-north-4.myhuaweicloud.com",
      "category": "self",
      "city": "150900",
      "country": "CN",
      "projectID": "b6315dd3d0ff4be5b31a963256794989",
      "projectName": "cn-north-4",
      "provider": "huaweicloud",
      "region": "cn-north-4",
      "syncMode": "",
      "type": "cce"
    },
    "status": {
      "conditions": [
        {
          "lastTransitionTime": "2023-11-27T12:42:24.182645394+08:00",
          "reason": "ClusterAvailable",
          "status": "True",
          "type": "Ready"
        },
        {
          "lastTransitionTime": "2023-11-27T12:42:24.182646152+08:00",
          "reason": "ClusterAvailable",
          "status": "Available",
          "type": "Cluster"
        }
      ],
      "endpoints": [
        {
          "type": "Internal",
          "url": "https://192.168.1.44:5443"
        }
      ],
      "kubernetesVersion": "v1.27",
      "phase": "Available"
    }
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
