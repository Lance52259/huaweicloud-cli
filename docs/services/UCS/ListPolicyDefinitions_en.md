# ListPolicyDefinitions

This API is used to obtain the policy definition list.

- Service: UCS (UCS)
- API Version: v1
- Request: `GET /v1/policydefinitions`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud UCS ListPolicyDefinitions --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  items.[N].kind
    string    API type. The value is fixed at **ConstraintTemplate**.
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
  items.[N].spec
    object    Attribute details of the constraint template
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
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
