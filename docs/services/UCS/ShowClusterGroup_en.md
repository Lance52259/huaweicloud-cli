# ShowClusterGroup

This API is used to query a fleet.

- Service: UCS (UCS)
- API Version: v1
- Request: `GET /v1/clustergroups/{{clustergroupid}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --clustergroupid
    required    string    path    Fleet ID
```

## Examples

```bash
hcloud UCS ShowClusterGroup --cli-profile=profileName --clustergroupid=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  kind
    string    API type. The value is fixed at **ClusterGroup** and cannot be changed.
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
  spec.ruleNamespaces.[N]
    array<string>    List of namespaces associated with a permission policy
  spec.federationId
    string    Fleet federation ID
  spec.description
    string    Description
  spec.dnsSuffix.[N]
    array<string>    DNS suffix of the federation corresponding to the fleet. This parameter is visible after federation is enabled.
  spec.federationExpirationTimestamp
    string    Federation expiration timestamp
  spec.policyId
    string    Policy ID
  spec.federationVersion
    string    Fleet federation version
  spec.connectGatewayEndpoints.[N].type
    string    Currently, only **VPCEP** is supported.
  spec.connectGatewayEndpoints.[N].name
    string    Resource name. When **type** is set to **VPCEP**, the value is the VPCEP service name.
  spec.connectGatewayEndpoints.[N].id
    string    Resource ID. When **type** is set to **VPCEP**, the value is the VPCEP service ID.
  spec.connectGatewayEndpoints.[N].region
    string    Region where the resource is located
  status.conditions.[N].type
    string    Fleet type.
    
    - **Federation**: Federation is enabled for the fleet.
    - **Policy**: Permission policies are enabled for the fleet.
  status.conditions.[N].status
    string    Status of the federation or permission policy enabled for a fleet
  status.conditions.[N].reason
    string    Cause of status
  status.conditions.[N].message
    string    Status information
  status.conditions.[N].lastTransitionTime
    string    Status update time
```

## Output Examples

### Successful response example (HTTP 200)

```json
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
    "federationVersion": "v1.7.0"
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
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
