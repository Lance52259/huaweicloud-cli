# ShowConfigSet

This API is used to obtain details about a configuration set, including the repository source information.

- Service: UCS (UCS)
- API Version: v1
- Request: `GET /v1/configsets/{{configsetid}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --configsetid
    required    string    path    Configuration set ID
```

## Examples

```bash
hcloud UCS ShowConfigSet --cli-profile=profileName --configsetid=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  uid
    string    Configuration set UID
  name
    string    Configuration set name
  namespace
    string    Namespace
  configSetType
    string    Configuration set type
  repoName
    string    Repository name
  bucket
    object    Basic bucket information
  helmChart
    object    Basic information about a Helm chart
  gitRepository.metadata.name
    string    Repository name
  gitRepository.metadata.namespace
    string    Namespace
  gitRepository.metadata.uid
    string    UID
  gitRepository.metadata.resourceVersion
    string    Internal version ID of a resource. It is used for concurrency control.
  gitRepository.metadata.generation
    integer    Generation of the desired resource state. The value increases each time the **spec** is modified.
  gitRepository.metadata.creationTimestamp
    string    Creation time
  gitRepository.metadata.finalizers.[N]
    array<string>    Cleanup operations before the deletion
  gitRepository.metadata.managedFields.[N].manager
    string    Manager name
  gitRepository.metadata.managedFields.[N].operation
    string    Operation type that causes this entry being created. The value can only be **Apply** or **Update**.
  gitRepository.metadata.managedFields.[N].apiVersion
    string    Resource API version used by a manager for defining fields
  gitRepository.metadata.managedFields.[N].time
    string    Timestamp when this entry was created or last updated
  gitRepository.metadata.managedFields.[N].fieldsType
    string    Field structure format. The value is fixed at "FieldsV1".
  gitRepository.metadata.managedFields.[N].fieldsV1
    object    Information about the managed fields
  gitRepository.spec.url
    string    Git repository address
  gitRepository.spec.ref.branch
    string    Git branch to be checked out. If no other fields are defined, the **master** branch is checked out by default.
  gitRepository.spec.secretRef.name
    string    Referent name
  gitRepository.spec.interval
    string    Interval for periodically checking repository updates. For example, **1m** indicates 1 minute.
  gitRepository.spec.timeout
    string    Timeout duration for Git operations (such as clone). The default value is 60 seconds.
  gitRepository.status.observedGeneration
    integer    Version of the GitRepository processed by the controller last time
  gitRepository.status.conditions.[N]
    array<object>    Current GitRepository condition set, which includes different states of an object
  gitRepository.status.artifact.path
    string    Relative file path of the artifact
  gitRepository.status.artifact.url
    string    HTTP address, which can be used to download or access the artifact content
  gitRepository.status.artifact.revision
    string    Version identifier
  gitRepository.status.artifact.digest
    string    File digest, in the format of <algorithm>:<check-value>
  gitRepository.status.artifact.lastUpdateTime
    string    Last update time
  gitRepository.status.artifact.size
    integer    File size, in bytes
  helmRepository
    object    Helm repository information such as its definition and status
  repoStatus
    string    Repository status
  helmRelease
    object    Release configuration and status of a Helm chart
  kustomization.metadata.name
    string    Kustomization name
  kustomization.metadata.namespace
    string    Namespace
  kustomization.metadata.uid
    string    UID
  kustomization.metadata.resourceVersion
    string    Internal version ID of a resource. It is used for concurrency control.
  kustomization.metadata.generation
    integer    Generation of the desired resource state. The value increases each time the **spec** is modified.
  kustomization.metadata.creationTimestamp
    string    Creation time
  kustomization.metadata.finalizers.[N]
    array<string>    Cleanup operations before the deletion
  kustomization.spec.path
    string    Path of the **kustomization.yaml** file
  kustomization.spec.interval
    string    Interval at which the controller executes kustomization synchronization and verification
  kustomization.spec.timeout
    string    Timeout for the verification, application, and health check operations
  kustomization.spec.sourceRef.kind
    string    Type of the referent. The value must be **OCIRepository**, **GitRepository**, or **Bucket**.
  kustomization.spec.sourceRef.name
    string    Referent name
  kustomization.spec.targetNamespace
    string    Namespace to be set or overridden in the **kustomization.yaml** file
  kustomization.spec.prune
    boolean    Whether to enable garbage collection
  kustomization.status.observedGeneration
    integer    Last reconciled generation, which identifies the object generation processed by the controller
  kustomization.status.conditions.[N]
    array<object>    Status condition list of the current object
  kustomization.status.lastAttemptedRevision
    string    Revision of the last reconciliation attempt
  configSetStatus
    string    Configuration set status
  clusterInfo.clusterID
    string    Cluster ID
  clusterInfo.clusterName
    string    Cluster name
  clusterInfo.clusterPath
    string    Cluster path
  secretInfo.authMode
    string    Authentication mode
  secretInfo.secret
    object    Secret that stores the authentication credential
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "clusterInfo": {},
  "configSetType": "Kustomization",
  "gitRepository": {
    "metadata": {
      "creationTimestamp": "2023-03-20T13:49:01Z",
      "finalizers": [
        "finalizers.fluxcd.io"
      ],
      "generation": 1,
      "name": "podinfo-repo-21",
      "namespace": "default",
      "resourceVersion": "6048341",
      "uid": "d44adb1d-6a88-4f74-92b1-f96d6d797884"
    },
    "spec": {
      "interval": "1m0s",
      "ref": {
        "branch": "master"
      },
      "secretRef": {
        "name": "https-ca-credentials"
      },
      "timeout": "1m0s",
      "url": "https://github.com/wangyuan249/podinfo"
    },
    "status": {
      "artifact": {
        "lastUpdateTime": "2023-03-20T13:49:21Z",
        "path": "gitrepository/default/podinfo-repo-21/1abc44f0d8dd6cd9df76090ea4ad694b70e03ee4.tar.gz",
        "revision": "master/1abc44f0d8dd6cd9df76090ea4ad694b70e03ee4",
        "size": 92464,
        "url": "http://source-controller.flux-system.svc.cluster.local./gitrepository/default/podinfo-repo-21/1abc44f0d8dd6cd9df76090ea4ad694b70e03ee4.tar.gz"
      },
      "conditions": [
        {
          "lastTransitionTime": "2023-03-23T23:32:54Z",
          "message": "stored artifact for revision 'master/1abc44f0d8dd6cd9df76090ea4ad694b70e03ee4'",
          "observedGeneration": 1,
          "reason": "Succeeded",
          "status": "True",
          "type": "Ready"
        },
        {
          "lastTransitionTime": "2023-03-20T13:49:21Z",
          "message": "stored artifact for revision 'master/1abc44f0d8dd6cd9df76090ea4ad694b70e03ee4'",
          "observedGeneration": 1,
          "reason": "Succeeded",
          "status": "True",
          "type": "ArtifactInStorage"
        }
      ],
      "observedGeneration": 1
    }
  },
  "kustomization": {
    "metadata": {
      "creationTimestamp": "2023-03-20T13:49:01Z",
      "finalizers": [
        "finalizers.fluxcd.io"
      ],
      "generation": 1,
      "name": "config-0320-10",
      "namespace": "default",
      "resourceVersion": "5098199",
      "uid": "990eb189-e5e0-41d8-a75b-b1622d9dcc34"
    },
    "spec": {
      "interval": "0s",
      "path": "kustomize-not-found",
      "prune": false,
      "sourceRef": {
        "kind": "GitRepository",
        "name": "podinfo-repo-21"
      },
      "targetNamespace": "default"
    },
    "status": {
      "conditions": [
        {
          "lastTransitionTime": "2023-03-22T14:48:58Z",
          "message": "kustomization path not found: stat /tmp/kustomization-2606438047/kustomize-not-found: no such file or directory",
          "reason": "ArtifactFailed",
          "status": "False",
          "type": "Ready"
        }
      ],
      "lastAttemptedRevision": "master/1abc44f0d8dd6cd9df76090ea4ad694b70e03ee4",
      "observedGeneration": 1
    }
  },
  "name": "config-0320-10",
  "namespace": "default",
  "repoName": "podinfo-repo-21",
  "secretInfo": {}
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
