# ShowFederationProgress

This API is used to query the federation enabling progress.

- Service: UCS (UCS)
- API Version: v1
- Request: `GET /v1/clustergroups/{{clustergroupid}}/federations/progress`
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
hcloud UCS ShowFederationProgress --cli-profile=profileName --clustergroupid=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  kind
    string    API type.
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
  spec.type
    string    Job Type
  spec.federationUID
    string    Federation UID
  spec.resourceID
    string    Resource ID
  spec.resourceName
    string    Resource Name
  spec.extendparam
    string    Extended parameter
  status.phase
    string    Job phase
  status.reason
    string    Job reason
  status.completionTime
    string    Job completion time
  status.startTime
    string    Job Start Time
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "v3",
  "kind": "Job",
  "metadata": {
    "creationTimestamp": "2023-07-31 13:16:20.715779 +0000 UTC",
    "uid": "70b5a14f-2fa4-11ee-bf07-0255ac1000b9",
    "updateTimestamp": "2023-07-31 13:17:24.497868 +0000 UTC"
  },
  "spec": {
    "federationUID": "70acf480-2fa4-11ee-ad1d-0255ac1001c4",
    "resourceID": "70acf480-2fa4-11ee-ad1d-0255ac1001c4",
    "resourceName": "70acf480-2fa4-11ee-ad1d-0255ac1001c4",
    "subJobs": [
      {
        "apiVersion": "v3",
        "kind": "Job",
        "metadata": {
          "creationTimestamp": "2023-07-31 13:16:20.740512 +0000 UTC",
          "uid": "70b66b9a-2fa4-11ee-bf07-0255ac1000b9",
          "updateTimestamp": "2023-07-31 13:16:22.100528 +0000 UTC"
        },
        "spec": {
          "federationUID": "70acf480-2fa4-11ee-ad1d-0255ac1001c4",
          "type": "InstallFederationChart"
        },
        "status": {
          "completionTime": "2023-07-31 13:16:22.100528 +0000 UTC",
          "phase": "Success",
          "startTime": "2023-07-31 13:16:22.100528 +0000 UTC"
        }
      },
      {
        "apiVersion": "v3",
        "kind": "Job",
        "metadata": {
          "creationTimestamp": "2023-07-31 13:16:20.736232 +0000 UTC",
          "uid": "70b66b68-2fa4-11ee-bf07-0255ac1000b9",
          "updateTimestamp": "2023-07-31 13:17:24.490359 +0000 UTC"
        },
        "spec": {
          "extendParam": {
            "JobExtendParamKeyElbID": "69694819-67dc-44ac-ab6e-9b18087c5c4c"
          },
          "federationUID": "70acf480-2fa4-11ee-ad1d-0255ac1001c4",
          "type": "CreateNetworkResource"
        },
        "status": {
          "completionTime": "2023-07-31 13:17:24.490359 +0000 UTC",
          "phase": "Success",
          "startTime": "2023-07-31 13:16:20.744891 +0000 UTC"
        }
      },
      {
        "apiVersion": "v3",
        "kind": "Job",
        "metadata": {
          "creationTimestamp": "2023-07-31 13:16:20.731295 +0000 UTC",
          "uid": "70b66afa-2fa4-11ee-bf07-0255ac1000b9",
          "updateTimestamp": "2023-07-31 13:16:22.100452 +0000 UTC"
        },
        "spec": {
          "federationUID": "70acf480-2fa4-11ee-ad1d-0255ac1001c4",
          "type": "CreateCert"
        },
        "status": {
          "completionTime": "2023-07-31 13:16:22.100452 +0000 UTC",
          "phase": "Success",
          "startTime": "2023-07-31 13:16:22.100452 +0000 UTC"
        }
      },
      {
        "apiVersion": "v3",
        "kind": "Job",
        "metadata": {
          "creationTimestamp": "2023-07-31 13:16:20.726434 +0000 UTC",
          "uid": "70b66ad0-2fa4-11ee-bf07-0255ac1000b9",
          "updateTimestamp": "2023-07-31 13:16:22.093902 +0000 UTC"
        },
        "spec": {
          "federationUID": "70acf480-2fa4-11ee-ad1d-0255ac1001c4",
          "type": "CreateNode"
        },
        "status": {
          "completionTime": "2023-07-31 13:16:22.093902 +0000 UTC",
          "phase": "Success",
          "startTime": "2023-07-31 13:16:20.745187 +0000 UTC"
        }
      }
    ],
    "type": "CreateFederationContainer"
  },
  "status": {
    "completionTime": "2023-07-31 13:17:24.497868 +0000 UTC",
    "phase": "Success",
    "startTime": "2023-07-31 13:16:20.721007 +0000 UTC"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
