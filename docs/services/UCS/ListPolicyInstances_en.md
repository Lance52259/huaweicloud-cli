# ListPolicyInstances

This API is used to obtain the policy instance list.

- Service: UCS (UCS)
- API Version: v1
- Request: `GET /v1/policyinstances`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud UCS ListPolicyInstances --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  items.[N].kind
    string    API type
  items.[N].apiVersion
    string    API version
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
  items.[N].spec.constraint.kind
    string    API type
  items.[N].spec.constraint.apiVersion
    string    API version
  items.[N].spec.constraint.metadata.uid
    string    Resource ID
  items.[N].spec.constraint.metadata.name
    string    Resource name
  items.[N].spec.constraint.metadata.generateName
    string    If no name is provided, the server uses the prefix to generate a unique name.
  items.[N].spec.constraint.metadata.namespace
    string    Namespace
  items.[N].spec.constraint.metadata.labels.{*}
    string    Label
  items.[N].spec.constraint.metadata.annotations.{*}
    string    Annotation
  items.[N].spec.constraint.metadata.creationTimestamp
    string    Creation time
  items.[N].spec.constraint.metadata.updateTimestamp
    string    Update time
  items.[N].spec.constraint.metadata.resourceVersion
    string    Internal version of a resource
  items.[N].spec.constraint.metadata.generation
    string    Generation of the desired resource state
  items.[N].spec.constraint.metadata.managedFields.[N].manager
    string    Manager name
  items.[N].spec.constraint.metadata.managedFields.[N].operation
    string    Operation type that causes this entry being created. The value can only be **Apply** or **Update**.
  items.[N].spec.constraint.metadata.managedFields.[N].apiVersion
    string    Resource API version used by a manager for defining fields
  items.[N].spec.constraint.metadata.managedFields.[N].time
    string    Timestamp when this entry was created or last updated
  items.[N].spec.constraint.metadata.managedFields.[N].fieldsType
    string    Field structure format. The value is fixed at "FieldsV1".
  items.[N].spec.constraint.metadata.managedFields.[N].fieldsV1
    object    Information about the managed fields
  items.[N].spec.constraint.metadata.ownerReferences.[N].apiVersion
    string    API version of the referent
  items.[N].spec.constraint.metadata.ownerReferences.[N].kind
    string    Type of the referent
  items.[N].spec.constraint.metadata.ownerReferences.[N].name
    string    Name of the referent
  items.[N].spec.constraint.metadata.ownerReferences.[N].uid
    string    UID of the referent
  items.[N].spec.constraint.metadata.ownerReferences.[N].controller
    boolean    If the value is **true**, this reference points to the controller that manages the resource.
  items.[N].spec.constraint.metadata.ownerReferences.[N].blockOwnerDeletion
    boolean    If the value is **true** and the owner has a finalizer named **foregroundDeletion**, the owner cannot be deleted until this reference is removed.
  items.[N].spec.constraint.spec.enforcementAction
    string    Policy enforcement action. The options are **warn** and **deny**.
  items.[N].spec.constraint.spec.match.kinds.[N].apiGroups.[N]
    array<string>    API group that a resource belongs to
  items.[N].spec.constraint.spec.match.kinds.[N].kinds.[N]
    array<string>    Resource type
  items.[N].spec.constraint.spec.match.namespaces.[N]
    array<string>    Namespace
  items.[N].spec.constraint.spec.parameters
    object    Variable parameters
  items.[N].spec.constraintTemplateID
    string    Constraint template ID
  items.[N].spec.domainID
    string    Domain ID of a user
  items.[N].spec.targetScope
    string    Policy instance delivery scope. The value can be **cluster** or **fleet**.
  items.[N].spec.targetID
    string    Object that the policy instance is delivered to. The value can be **clusterID** or **clustergroupID**.
  items.[N].status.violations.[N].clusterID
    string    ID of the cluster to be audited
  items.[N].status.violations.[N].auditTimestamp
    string    Audit time
  items.[N].status.violations.[N].clusterViolations.[N].kind
    string    Non-compliant resource type
  items.[N].status.violations.[N].clusterViolations.[N].name
    string    Non-compliant resource name
  items.[N].status.violations.[N].clusterViolations.[N].namespace
    string    Namespace of the non-compliant resource
  items.[N].status.violations.[N].clusterViolations.[N].message
    string    Violation details
  items.[N].status.violations.[N].clusterViolations.[N].enforcementAction
    string    Enforcement action
  items.[N].status.violations.[N].clusterEvents.[N].firstTimestamp
    string    Time when there was an interception event for the first time
  items.[N].status.violations.[N].clusterEvents.[N].resourceKind
    string    Resource type of an interception event
  items.[N].status.violations.[N].clusterEvents.[N].resourceName
    string    Resource name of an interception event
  items.[N].status.violations.[N].clusterEvents.[N].resourceNamespace
    string    Resource namespace of an interception event. Leave this field empty if there is no namespace.
  items.[N].status.violations.[N].clusterEvents.[N].message
    string    Interception event details
  items.[N].status.violations.[N].warnEvents.[N].firstTimestamp
    string    Time when there was an interception event for the first time
  items.[N].status.violations.[N].warnEvents.[N].resourceKind
    string    Resource type of an interception event
  items.[N].status.violations.[N].warnEvents.[N].resourceName
    string    Resource name of an interception event
  items.[N].status.violations.[N].warnEvents.[N].resourceNamespace
    string    Resource namespace of an interception event. Leave this field empty if there is no namespace.
  items.[N].status.violations.[N].warnEvents.[N].message
    string    Interception event details
  kind
    string    API type
  apiVersion
    string    API version
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "apiVersion": "constraints.gatekeeper.sh/v1beta1",
      "kind": "K8sPSPVolumeTypes",
      "metadata": {
        "creationTimestamp": "2024-01-15 02:28:26.986054 +0000 UTC",
        "name": "k8spspvolumetypes-lmjw9v",
        "uid": "c38ecd83-b34d-11ee-a9a6-0255ac10004d",
        "updateTimestamp": "2024-01-15 02:28:26.986054 +0000 UTC"
      },
      "spec": {
        "constraint": {
          "apiVersion": "constraints.gatekeeper.sh/v1beta1",
          "kind": "K8sPSPVolumeTypes",
          "metadata": {
            "name": "k8spspvolumetypes-lmjw9v"
          },
          "spec": {
            "enforcementAction": "deny",
            "match": {
              "kinds": [
                {
                  "kinds": [
                    "Pod"
                  ]
                }
              ],
              "namespaces": [
                "default"
              ]
            },
            "parameters": {
              "volumes": [
                "22"
              ]
            }
          }
        },
        "constraintTemplateID": "26b13a89-cefa-11ed-9f2c-0255ac10003c",
        "domainID": "05495693d180d3c90f9ec0171879f760",
        "targetID": "9c819dca-9a81-11ee-b1ab-0255ac100040",
        "targetScope": "fleet"
      },
      "status": {}
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
