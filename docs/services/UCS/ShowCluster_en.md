# ShowCluster

This API is used to query a cluster. The cluster ID must comply with the Kubernetes UUID format rules, and you must have the required permission on the corresponding cluster. Otherwise, the authentication fails.

- Service: UCS (UCS)
- API Version: v1
- Request: `GET /v1/clusters/{{clusterid}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --clusterid
    required    string    path    Cluster ID
```

## Examples

```bash
hcloud UCS ShowCluster --cli-profile=profileName --clusterid=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  kind
    string    API type. The value is fixed at **Cluster** and cannot be changed.
  apiVersion
    string    API version. The value is fixed at **v1** and cannot be changed.
  metadata.uid
    string    Resource ID
  metadata.name
    string    Resource name
  metadata.generateName
    string    If no name is provided, the server uses the prefix to generate a unique name.
  metadata.namespace
    string    Namespace
  metadata.labels.{*}
    string    Label
  metadata.annotations.{*}
    string    Annotation
  metadata.creationTimestamp
    string    Creation time
  metadata.updateTimestamp
    string    Update time
  metadata.resourceVersion
    string    Internal version of a resource
  metadata.generation
    string    Generation of the desired resource state
  metadata.managedFields.[N].manager
    string    Manager name
  metadata.managedFields.[N].operation
    string    Operation type that causes this entry being created. The value can only be **Apply** or **Update**.
  metadata.managedFields.[N].apiVersion
    string    Resource API version used by a manager for defining fields
  metadata.managedFields.[N].time
    string    Timestamp when this entry was created or last updated
  metadata.managedFields.[N].fieldsType
    string    Field structure format. The value is fixed at "FieldsV1".
  metadata.managedFields.[N].fieldsV1
    object    Information about the managed fields
  metadata.ownerReferences.[N].apiVersion
    string    API version of the referent
  metadata.ownerReferences.[N].kind
    string    Type of the referent
  metadata.ownerReferences.[N].name
    string    Name of the referent
  metadata.ownerReferences.[N].uid
    string    UID of the referent
  metadata.ownerReferences.[N].controller
    boolean    If the value is **true**, this reference points to the controller that manages the resource.
  metadata.ownerReferences.[N].blockOwnerDeletion
    boolean    If the value is **true** and the owner has a finalizer named **foregroundDeletion**, the owner cannot be deleted until this reference is removed.
  spec.syncMode
    string    Synchronization mode between the cluster and the Karmada control plane
  spec.clusterGroupID
    string    Fleet ID
  spec.manageType
    string    Cluster type.
    
    - **grouped**: clusters added to a fleet
    - **discrete**: clusters not in any fleet
  spec.ruleNamespaces.[N].rules.[N].ruleID
    string    Permission policy ID
  spec.ruleNamespaces.[N].rules.[N].ruleName
    string    Permission policy name
  spec.ruleNamespaces.[N].namespaces.[N]
    array<string>    Namespace list
  spec.apiEndpoint
    string    API server address
  spec.secretRef.namespace
    string    Resource namespace
  spec.secretRef.name
    string    Resource name
  spec.insecureSkipTLSVerification
    boolean    Whether to skip HTTPS verification
  spec.proxyURL
    string    Proxy URL
  spec.provider
    string    Provider
  spec.type
    string    Type
  spec.category
    string    Category
  spec.enableDistMgt
    boolean    Whether CCE Turbo clusters can manage edge infrastructure
  spec.region
    string    Region
  spec.country
    string    Country
  spec.city
    string    City
  spec.projectID
    string    Project ID
  spec.projectName
    string    Project name
  spec.zone
    string    Region
  spec.taints.[N].key
    string    Key
  spec.taints.[N].value
    string    Value
  spec.taints.[N].effect
    string    Effect information
  spec.taints.[N].timeadded
    string    Timestamp information
  spec.IsDownloadedCert
    boolean    Whether the certificate has been downloaded
  spec.policyId
    string    Policy ID
  spec.operatorNamespace
    string    Domain ID of the cluster
  spec.connectProxyEndpoints.[N].type
    string    Currently, only **VPCEP** is supported.
  spec.connectProxyEndpoints.[N].name
    string    Resource name. When **type** is set to **VPCEP**, the value is the VPCEP service name.
  spec.connectProxyEndpoints.[N].id
    string    Resource ID. When **type** is set to **VPCEP**, the value is the VPCEP service ID.
  spec.connectProxyEndpoints.[N].region
    string    Region where the resource is located
  status.kubernetesVersion
    string    Kubernetes version
  status.conditions.[N].type
    string    Status type
  status.conditions.[N].status
    string    Status
  status.conditions.[N].observedgeneration
    integer    Version of a status object
  status.conditions.[N].lastTransitionTime
    string    Last status update time
  status.conditions.[N].reason
    string    Cause of status
  status.conditions.[N].message
    string    Status information
  status.nodeSummary.totalNum
    integer    Number of all nodes in a cluster
  status.nodeSummary.readyNum
    integer    Number of ready nodes in a cluster
  status.resourceSummary.allocatable.{*}
    object    Allocable resources
  status.resourceSummary.allocating.{*}
    object    Resources in allocation
  status.resourceSummary.allocated.{*}
    object    Allocated resources
  status.resourceSummary.capacity.{*}
    object    Total resources
  status.endpoints
    object    Endpoint
  status.phase
    string    Phase information
  status.reason
    string    Reason of the last change
  status.message
    string    Details about the last state transition
  status.arrearFreeze
    string    Frozen due to arrears
  status.policeFreeze
    string    Frozen for legal reasons
  status.apiEnablements.[N].groupVersion
    string    Resource group version
  status.apiEnablements.[N].resources.[N].name
    string    Resource name
  status.apiEnablements.[N].resources.[N].kind
    string    Resource category
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "v1",
  "kind": "Cluster",
  "metadata": {
    "creationTimestamp": "2023-11-02T06:36:14Z",
    "labels": {
      "FeatureGates": "elbv3,SupportClientCertificateRevocation,xGPU"
    },
    "name": "test-cluster",
    "uid": "b0d1ecb5-7947-11ee-9467-0255ac1001bf"
  },
  "spec": {
    "IsDownloadedCert": false,
    "category": "self",
    "city": "150900",
    "clusterGroupID": "bffbb35b-7949-11ee-886c-0255ac100037",
    "connectProxyEndpoints": [
      {
        "id": "5fc05258-f125-48f5-8a0a-a724a37f5ff1",
        "name": "cn-north-4.5fc05258-f125-48f5-8a0a-a724a37f5ff1",
        "region": "cn-north-4",
        "type": "VPCEP"
      }
    ],
    "country": "CN",
    "manageType": "grouped",
    "operatorNamespace": "2cd7ebd02e4743eba4e6342c09e49344",
    "projectID": "b6315dd3d0ff4be5b31a963256794989",
    "projectName": "cn-north-4",
    "provider": "huaweicloud",
    "region": "cn-north-4",
    "syncMode": "",
    "type": "cce"
  },
  "status": {
    "arrearFreeze": "false",
    "conditions": [
      {
        "lastTransitionTime": "2023-11-27T11:05:09+08:00",
        "reason": "ClusterAvailable",
        "status": "True",
        "type": "Ready"
      },
      {
        "lastTransitionTime": "2023-11-27T11:05:09+08:00",
        "reason": "ClusterAvailable",
        "status": "Available",
        "type": "Cluster"
      },
      {
        "lastTransitionTime": "2023-11-14T14:31:58.744215+08:00",
        "status": "Federalized",
        "type": "Federation"
      }
    ],
    "endpoints": [
      {
        "type": "Internal",
        "url": "https://192.168.1.251:5443"
      }
    ],
    "kubernetesVersion": "v1.25",
    "phase": "Available",
    "policeFreeze": "false"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
