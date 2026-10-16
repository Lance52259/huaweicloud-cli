# ListAddonInstances

This API is used to obtain the add-on instance list.

- Service: UCS (UCS)
- API Version: v1
- Request: `GET /v1/addons`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --cluster_id
    required    string    query    Cluster ID
  --addon_template_name
    optional    string    query    Whether to use the add-on status stored in the database
  --is_database_status
    optional    string    query    Add-on package name
```

## Examples

```bash
hcloud UCS ListAddonInstances --cli-profile=profileName --cluster_id=value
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
  items.[N].kind
    string    API type. The value must be **Addon**.
  items.[N].apiVersion
    string    API version. The value must be **v3**.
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
  items.[N].spec.clusterID
    string    Cluster ID
  items.[N].spec.version
    string    Add-on version
  items.[N].spec.addonTemplateName
    string    Add-on template name
  items.[N].spec.addonTemplateType
    string    Add-on template type
  items.[N].spec.addonTemplateLogo
    string    Add-on template logo
  items.[N].spec.addonTemplateLabels.[N]
    array<string>    Add-on template label
  items.[N].spec.description
    string    Description
  items.[N].spec.values.{*}
    object    Add-on instance configuration parameters
  items.[N].spec.parameters.dry_run
    boolean    Whether to simulate only the installation process
  items.[N].spec.parameters.replace
    boolean    Whether to allow the reuse of existing names
  items.[N].spec.parameters.recreate
    boolean    Whether to forcibly recreate resources
  items.[N].spec.parameters.no_hooks
    boolean    Whether hooks are forbidden
  items.[N].spec.parameters.reset_values
    boolean    Used for resetting **values** during the update
  items.[N].spec.parameters.name_template
    string    Name template of the resources to be published
  items.[N].spec.parameters.release_version
    integer    Source version for rollback
  items.[N].spec.parameters.include_hooks
    boolean    Whether hooks are allowed during the update or deletion
  items.[N].spec.namespace
    string    Namespace
  items.[N].status.status
    string    Status
  items.[N].status.Reason
    string    Reason for the change
  items.[N].status.message
    string    Change details
  items.[N].status.targetVersions.[N]
    array<string>    Target version
  items.[N].status.currentVersion.id
    string    Add-on package version ID
  items.[N].status.currentVersion.version
    string    Add-on version
  items.[N].status.currentVersion.input.{*}
    object    Input
  items.[N].status.currentVersion.stable
    boolean    Whether the add-on version is a stable release
  items.[N].status.currentVersion.translate.{*}
    object    Translation information used by the GUI
  items.[N].status.currentVersion.supportVersions.[N].category
    string    Supported cluster types
  items.[N].status.currentVersion.supportVersions.[N].clusterType
    string    Supported cluster types (such as **BareMetal**, **VirtualMachine**, and **Windows**)
  items.[N].status.currentVersion.supportVersions.[N].clusterVersion.[N]
    array<string>    Supported cluster versions (regular expressions are supported, for example, .* matches all cluster versions)
  items.[N].status.currentVersion.creationTimestamp
    string    Record creation time
  items.[N].status.currentVersion.updateTimestamp
    string    Record update time
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "apiVersion": "v3",
      "kind": "Addon",
      "metadata": {
        "creationTimestamp": "2025-10-15T09:03:57Z",
        "name": "log-agent",
        "uid": "929633dc-2dae-4db7-84e4-a33c91370d53",
        "updateTimestamp": "2025-10-15T09:04:24Z"
      },
      "spec": {
        "addonTemplateLabels": [
          "Maintenance"
        ],
        "addonTemplateLogo": "",
        "addonTemplateName": "log-agent",
        "addonTemplateType": "helm",
        "clusterID": "871bfe78-0528-4267-8a94-d19139210f80",
        "description": "log-agent is a logging collector and forward center.",
        "namespace": "monitoring",
        "parameters": {
          "name_template": "",
          "no_hooks": false,
          "release_version": 0,
          "reset_values": false
        },
        "version": "1.7.14"
      },
      "status": {
        "Reason": "",
        "currentVersion": {
          "creationTimestamp": "2025-09-17T07:59:47Z",
          "id": "",
          "stable": true,
          "updateTimestamp": "2025-09-17T07:59:47Z",
          "version": "1.7.14"
        },
        "message": "",
        "status": "running"
      }
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
