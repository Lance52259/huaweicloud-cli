# ShowPolicyDefinition

This API is used to obtain a policy definition.

- Service: UCS (UCS)
- API Version: v1
- Request: `GET /v1/policydefinitions/{{policydefinitionid}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --policydefinitionid
    required    string    path    Policy definition ID
```

## Examples

```bash
hcloud UCS ShowPolicyDefinition --cli-profile=profileName --policydefinitionid=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  kind
    string    API type. The value is fixed at **ConstraintTemplate**.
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
  spec
    object    Attribute details of the constraint template
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "templates.gatekeeper.sh/v1beta1",
  "kind": "ConstraintTemplate",
  "metadata": {
    "annotations": {
      "description-chinese": "Restricting the volume mount type used by pods",
      "name-chinese": "K8sPSPVolumeTypes",
      "tag-chinese": "Container/Application security policy"
    },
    "creationTimestamp": "2023-02-16 12:53:43.050938 +0000 UTC",
    "name": "k8spspvolumetypes",
    "uid": "f1519ae2-adf8-11ed-9f9c-0255ac100186",
    "updateTimestamp": "2025-11-05 03:29:41.797896 +0000 UTC"
  },
  "spec": {
    "constraintTemplate": {
      "apiVersion": "templates.gatekeeper.sh/v1",
      "kind": "ConstraintTemplate",
      "metadata": {
        "annotations": {
          "description": "Restricts mountable volume types to those specified by the user. Corresponds to the `volumes` field in a PodSecurityPolicy.",
          "description-chinese": "Restricting the volume mount type used by pods",
          "level": "3",
          "metadata.gatekeeper.sh/title": "Volume Types",
          "metadata.gatekeeper.sh/version": "1.0.0",
          "name-chinese": "K8sPSPVolumeTypes",
          "tag": "Container/ApplicationSecurityPolicies",
          "tag-chinese": "Container/Application security policy",
          "targetKind": "Pod",
          "type": "security"
        },
        "name": "k8spspvolumetypes"
      }
    },
    "description": "Restricts mountable volume types to those specified by the user. Corresponds to the `volumes` field in a PodSecurityPolicy.",
    "level": "3",
    "official": true,
    "officialTag": "Container/ApplicationSecurityPolicies",
    "tag": "k1",
    "targetKind": "Pod",
    "type": "security"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
