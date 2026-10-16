# ShowPolicyInstance

This API is used to obtain a specific policy instance.

- Service: UCS (UCS)
- API Version: v1
- Request: `GET /v1/policyinstances/{{policyinstanceid}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --policyinstanceid
    required    string    path    Policy instance ID
```

## Examples

```bash
hcloud UCS ShowPolicyInstance --cli-profile=profileName --policyinstanceid=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  kind
    string    API type
  apiVersion
    string    API version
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
  spec.constraint.kind
    string    API type
  spec.constraint.apiVersion
    string    API version
  spec.constraint.metadata.uid
    string    Resource ID
  spec.constraint.metadata.name
    string    Resource name
  spec.constraint.metadata.generateName
    string    If no name is provided, the server uses the prefix to generate a unique name.
  spec.constraint.metadata.namespace
    string    Namespace
  spec.constraint.metadata.labels.{*}
    string    Label
  spec.constraint.metadata.annotations.{*}
    string    Annotation
  spec.constraint.metadata.creationTimestamp
    string    Creation time
  spec.constraint.metadata.updateTimestamp
    string    Update time
  spec.constraint.metadata.resourceVersion
    string    Internal version of a resource
  spec.constraint.metadata.generation
    string    Generation of the desired resource state
  spec.constraint.metadata.managedFields.[N].manager
    string    Manager name
  spec.constraint.metadata.managedFields.[N].operation
    string    Operation type that causes this entry being created. The value can only be **Apply** or **Update**.
  spec.constraint.metadata.managedFields.[N].apiVersion
    string    Resource API version used by a manager for defining fields
  spec.constraint.metadata.managedFields.[N].time
    string    Timestamp when this entry was created or last updated
  spec.constraint.metadata.managedFields.[N].fieldsType
    string    Field structure format. The value is fixed at "FieldsV1".
  spec.constraint.metadata.managedFields.[N].fieldsV1
    object    Information about the managed fields
  spec.constraint.metadata.ownerReferences.[N].apiVersion
    string    API version of the referent
  spec.constraint.metadata.ownerReferences.[N].kind
    string    Type of the referent
  spec.constraint.metadata.ownerReferences.[N].name
    string    Name of the referent
  spec.constraint.metadata.ownerReferences.[N].uid
    string    UID of the referent
  spec.constraint.metadata.ownerReferences.[N].controller
    boolean    If the value is **true**, this reference points to the controller that manages the resource.
  spec.constraint.metadata.ownerReferences.[N].blockOwnerDeletion
    boolean    If the value is **true** and the owner has a finalizer named **foregroundDeletion**, the owner cannot be deleted until this reference is removed.
  spec.constraint.spec.enforcementAction
    string    Policy enforcement action. The options are **warn** and **deny**.
  spec.constraint.spec.match.kinds.[N].apiGroups.[N]
    array<string>    API group that a resource belongs to
  spec.constraint.spec.match.kinds.[N].kinds.[N]
    array<string>    Resource type
  spec.constraint.spec.match.namespaces.[N]
    array<string>    Namespace
  spec.constraint.spec.parameters
    object    Variable parameters
  spec.constraintTemplateID
    string    Constraint template ID
  spec.domainID
    string    Domain ID of a user
  spec.targetScope
    string    Policy instance delivery scope. The value can be **cluster** or **fleet**.
  spec.targetID
    string    Object that the policy instance is delivered to. The value can be **clusterID** or **clustergroupID**.
  status.violations.[N].clusterID
    string    ID of the cluster to be audited
  status.violations.[N].auditTimestamp
    string    Audit time
  status.violations.[N].clusterViolations.[N].kind
    string    Non-compliant resource type
  status.violations.[N].clusterViolations.[N].name
    string    Non-compliant resource name
  status.violations.[N].clusterViolations.[N].namespace
    string    Namespace of the non-compliant resource
  status.violations.[N].clusterViolations.[N].message
    string    Violation details
  status.violations.[N].clusterViolations.[N].enforcementAction
    string    Enforcement action
  status.violations.[N].clusterEvents.[N].firstTimestamp
    string    Time when there was an interception event for the first time
  status.violations.[N].clusterEvents.[N].resourceKind
    string    Resource type of an interception event
  status.violations.[N].clusterEvents.[N].resourceName
    string    Resource name of an interception event
  status.violations.[N].clusterEvents.[N].resourceNamespace
    string    Resource namespace of an interception event. Leave this field empty if there is no namespace.
  status.violations.[N].clusterEvents.[N].message
    string    Interception event details
  status.violations.[N].warnEvents.[N].firstTimestamp
    string    Time when there was an interception event for the first time
  status.violations.[N].warnEvents.[N].resourceKind
    string    Resource type of an interception event
  status.violations.[N].warnEvents.[N].resourceName
    string    Resource name of an interception event
  status.violations.[N].warnEvents.[N].resourceNamespace
    string    Resource namespace of an interception event. Leave this field empty if there is no namespace.
  status.violations.[N].warnEvents.[N].message
    string    Interception event details
```

## Output Examples

### Successful response example (HTTP 200)

```json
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
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
