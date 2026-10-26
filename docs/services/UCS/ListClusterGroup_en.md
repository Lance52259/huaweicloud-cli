# ListClusterGroup

This API is used to list all fleets.

- Service: UCS (UCS)
- API Version: v1
- Request: `GET /v1/clustergroups`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --limit
    optional    integer    query    The number of records allowed on each page when the list is queried by page. The default value is **-1**.
  --offset
    optional    integer    query    Start offset when the list is queried by page. The default value is **0**.
  --order
    optional    string    query    Sorting order when the list is queried by page. The value can be **desc** or **asc**.
  --order_by
    optional    string    query    Sorting parameter when the list is queried by page. The value can be **create_at** or **update_at**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud UCS ListClusterGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud UCS ListClusterGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "order": "value",
    "order_by": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud UCS ListClusterGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  items.[N].kind
    string    API type. The value is fixed at **ClusterGroup** and cannot be changed.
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
  items.[N].spec.ruleNamespaces.[N]
    array<string>    List of namespaces associated with a permission policy
  items.[N].spec.federationId
    string    Fleet federation ID
  items.[N].spec.description
    string    Description
  items.[N].spec.dnsSuffix.[N]
    array<string>    DNS suffix of the federation corresponding to the fleet. This parameter is visible after federation is enabled.
  items.[N].spec.federationExpirationTimestamp
    string    Federation expiration timestamp
  items.[N].spec.policyId
    string    Policy ID
  items.[N].spec.federationVersion
    string    Fleet federation version
  items.[N].spec.connectGatewayEndpoints.[N].type
    string    Currently, only **VPCEP** is supported.
  items.[N].spec.connectGatewayEndpoints.[N].name
    string    Resource name. When **type** is set to **VPCEP**, the value is the VPCEP service name.
  items.[N].spec.connectGatewayEndpoints.[N].id
    string    Resource ID. When **type** is set to **VPCEP**, the value is the VPCEP service ID.
  items.[N].spec.connectGatewayEndpoints.[N].region
    string    Region where the resource is located
  items.[N].status.conditions.[N].type
    string    Fleet type.
    
    - **Federation**: Federation is enabled for the fleet.
    - **Policy**: Permission policies are enabled for the fleet.
  items.[N].status.conditions.[N].status
    string    Status of the federation or permission policy enabled for a fleet
  items.[N].status.conditions.[N].reason
    string    Cause of status
  items.[N].status.conditions.[N].message
    string    Status information
  items.[N].status.conditions.[N].lastTransitionTime
    string    Status update time
  total
    integer    Total number of records on all pages
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "apiVersion": "v1",
      "kind": "ClusterGroup",
      "metadata": {
        "creationTimestamp": "2023-11-02 06:33:35.558128 +0000 UTC",
        "name": "cluster-test",
        "uid": "bffbb35b-7949-11ee-886c-0255ac100037",
        "updateTimestamp": "2023-11-14 06:20:20.446476 +0000 UTC"
      },
      "spec": {
        "connectGatewayEndpoints": [
          {
            "id": "5fc05258-f125-48f5-8a0a-a724a37f5ff1",
            "name": "cn-north-4.5fc05258-f125-48f5-8a0a-a724a37f5ff1",
            "region": "cn-north-4",
            "type": "VPCEP"
          }
        ],
        "dnsSuffix": [
          "www.oidc.com"
        ],
        "federationId": "e2f27cc6-82b5-11ee-84e3-0255ac100032",
        "federationVersion": "v1.7.0-t1109"
      },
      "status": {
        "conditions": [
          {
            "lastTransitionTime": "0001-01-01T00:00:00Z",
            "message": "component volcano-scheduler is unhealthy",
            "reason": "FederationUnavailable",
            "status": "Unavailable",
            "type": "Federation"
          }
        ]
      }
    },
    {
      "apiVersion": "v1",
      "kind": "ClusterGroup",
      "metadata": {
        "creationTimestamp": "2023-07-15 03:25:39.253589 +0000 UTC",
        "name": "cluster-dev",
        "uid": "4557ad49-22bf-11ee-b0c9-0255ac10004b",
        "updateTimestamp": "2023-10-19 11:52:14.509405 +0000 UTC"
      },
      "spec": {},
      "status": {}
    },
    {
      "apiVersion": "v1",
      "kind": "ClusterGroup",
      "metadata": {
        "creationTimestamp": "2023-01-31 01:17:44.309185 +0000 UTC",
        "name": "test0131",
        "uid": "108f5981-a105-11ed-a23e-0255ac100032",
        "updateTimestamp": "2023-06-29 01:02:28.78095 +0000 UTC"
      },
      "spec": {},
      "status": {}
    }
  ],
  "total": 3
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
