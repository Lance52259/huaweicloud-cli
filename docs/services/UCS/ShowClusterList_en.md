# ShowClusterList

This API is used to query the cluster list.

- Service: UCS (UCS)
- API Version: v1
- Request: `GET /v1/clusters`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --category
    optional    string    query    Cluster category
  --clustergroupid
    optional    string    query    Fleet ID. If this parameter is not specified, all clusters are returned. If this parameter is specified, clusters that belong to the fleet are returned.
  --clusterids
    optional    string    query    Cluster ID. If there are multiple IDs, separate them using commas (,).
  --enablestatus
    optional    boolean    query    Whether to obtain the resource information of a cluster. If this parameter is left blank or set to **true**, the cluster resource summary is returned. If this parameter is set to **false**, the cluster status information is not returned. The default value is **true**.
  --limit
    optional    integer    query    The number of records allowed on each page when the list is queried by page. The default value is **-1**.
  --managetype
    optional    string    query    Cluster type for listing the clusters. The value can be **all**, **grouped**, or **discrete**. If this parameter is not specified, the default value is **all**.
    
    - **grouped**: clusters added to a fleet
    - **discrete**: clusters not in any fleet
    - **all**: all clusters
  --offset
    optional    integer    query    Start offset when the list is queried by page. The default value is **0**.
  --order
    optional    string    query    Sorting order when the list is queried by page. The value can be **desc** or **asc**.
  --order_by
    optional    string    query    Sorting parameter when the list is queried by page. The value can be **create_at** or **update_at**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud UCS ShowClusterList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud UCS ShowClusterList --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "category": "value",
    "clustergroupid": "value",
    "clusterids": "value",
    "enablestatus": true,
    "limit": 1,
    "managetype": "value",
    "offset": 1,
    "order": "value",
    "order_by": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud UCS ShowClusterList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  items.[N].kind
    string    API type. The value is fixed at **Cluster** and cannot be changed.
  items.[N].apiVersion
    string    API version. The value is fixed at **v1** and cannot be changed.
  items.[N].metadata.uid
    string    Resource ID
  items.[N].metadata.name
    string    Resource name
  items.[N].metadata.generateName
    string    If no name is provided, the server uses the prefix to generate a unique name.
  items.[N].metadata.namespace
    string    Namespace
  items.[N].metadata.labels.{*}
    string    Label
  items.[N].metadata.annotations.{*}
    string    Annotation
  items.[N].metadata.creationTimestamp
    string    Creation time
  items.[N].metadata.updateTimestamp
    string    Update time
  items.[N].metadata.resourceVersion
    string    Internal version of a resource
  items.[N].metadata.generation
    string    Generation of the desired resource state
  items.[N].metadata.managedFields.[N].manager
    string    Manager name
  items.[N].metadata.managedFields.[N].operation
    string    Operation type that causes this entry being created. The value can only be **Apply** or **Update**.
  items.[N].metadata.managedFields.[N].apiVersion
    string    Resource API version used by a manager for defining fields
  items.[N].metadata.managedFields.[N].time
    string    Timestamp when this entry was created or last updated
  items.[N].metadata.managedFields.[N].fieldsType
    string    Field structure format. The value is fixed at "FieldsV1".
  items.[N].metadata.managedFields.[N].fieldsV1
    object    Information about the managed fields
  items.[N].metadata.ownerReferences.[N].apiVersion
    string    API version of the referent
  items.[N].metadata.ownerReferences.[N].kind
    string    Type of the referent
  items.[N].metadata.ownerReferences.[N].name
    string    Name of the referent
  items.[N].metadata.ownerReferences.[N].uid
    string    UID of the referent
  items.[N].metadata.ownerReferences.[N].controller
    boolean    If the value is **true**, this reference points to the controller that manages the resource.
  items.[N].metadata.ownerReferences.[N].blockOwnerDeletion
    boolean    If the value is **true** and the owner has a finalizer named **foregroundDeletion**, the owner cannot be deleted until this reference is removed.
  items.[N].spec.syncMode
    string    Synchronization mode between the cluster and the Karmada control plane
  items.[N].spec.clusterGroupID
    string    Fleet ID
  items.[N].spec.manageType
    string    Cluster type.
    
    - **grouped**: clusters added to a fleet
    - **discrete**: clusters not in any fleet
  items.[N].spec.ruleNamespaces.[N].rules.[N].ruleID
    string    Permission policy ID
  items.[N].spec.ruleNamespaces.[N].rules.[N].ruleName
    string    Permission policy name
  items.[N].spec.ruleNamespaces.[N].namespaces.[N]
    array<string>    Namespace list
  items.[N].spec.apiEndpoint
    string    API server address
  items.[N].spec.secretRef.namespace
    string    Resource namespace
  items.[N].spec.secretRef.name
    string    Resource name
  items.[N].spec.insecureSkipTLSVerification
    boolean    Whether to skip HTTPS verification
  items.[N].spec.proxyURL
    string    Proxy URL
  items.[N].spec.provider
    string    Provider
  items.[N].spec.type
    string    Type
  items.[N].spec.category
    string    Category
  items.[N].spec.enableDistMgt
    boolean    Whether CCE Turbo clusters can manage edge infrastructure
  items.[N].spec.region
    string    Region
  items.[N].spec.country
    string    Country
  items.[N].spec.city
    string    City
  items.[N].spec.projectID
    string    Project ID
  items.[N].spec.projectName
    string    Project name
  items.[N].spec.zone
    string    Region
  items.[N].spec.taints.[N].key
    string    Key
  items.[N].spec.taints.[N].value
    string    Value
  items.[N].spec.taints.[N].effect
    string    Effect information
  items.[N].spec.taints.[N].timeadded
    string    Timestamp information
  items.[N].spec.IsDownloadedCert
    boolean    Whether the certificate has been downloaded
  items.[N].spec.policyId
    string    Policy ID
  items.[N].spec.operatorNamespace
    string    Domain ID of the cluster
  items.[N].spec.connectProxyEndpoints.[N].type
    string    Currently, only **VPCEP** is supported.
  items.[N].spec.connectProxyEndpoints.[N].name
    string    Resource name. When **type** is set to **VPCEP**, the value is the VPCEP service name.
  items.[N].spec.connectProxyEndpoints.[N].id
    string    Resource ID. When **type** is set to **VPCEP**, the value is the VPCEP service ID.
  items.[N].spec.connectProxyEndpoints.[N].region
    string    Region where the resource is located
  items.[N].status.kubernetesVersion
    string    Kubernetes version
  items.[N].status.conditions.[N].type
    string    Status type
  items.[N].status.conditions.[N].status
    string    Status
  items.[N].status.conditions.[N].observedgeneration
    integer    Version of a status object
  items.[N].status.conditions.[N].lastTransitionTime
    string    Last status update time
  items.[N].status.conditions.[N].reason
    string    Cause of status
  items.[N].status.conditions.[N].message
    string    Status information
  items.[N].status.nodeSummary.totalNum
    integer    Number of all nodes in a cluster
  items.[N].status.nodeSummary.readyNum
    integer    Number of ready nodes in a cluster
  items.[N].status.resourceSummary.allocatable.{*}
    object    Allocable resources
  items.[N].status.resourceSummary.allocating.{*}
    object    Resources in allocation
  items.[N].status.resourceSummary.allocated.{*}
    object    Allocated resources
  items.[N].status.resourceSummary.capacity.{*}
    object    Total resources
  items.[N].status.endpoints
    object    Endpoint
  items.[N].status.phase
    string    Phase information
  items.[N].status.reason
    string    Reason of the last change
  items.[N].status.message
    string    Details about the last state transition
  items.[N].status.arrearFreeze
    string    Frozen due to arrears
  items.[N].status.policeFreeze
    string    Frozen for legal reasons
  items.[N].status.apiEnablements.[N].groupVersion
    string    Resource group version
  items.[N].status.apiEnablements.[N].resources.[N].name
    string    Resource name
  items.[N].status.apiEnablements.[N].resources.[N].kind
    string    Resource category
  total
    integer    Total number of clusters
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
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
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
