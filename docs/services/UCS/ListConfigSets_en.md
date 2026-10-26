# ListConfigSets

This API is used to obtain information about all configuration sets.

- Service: UCS (UCS)
- API Version: v1
- Request: `GET /v1/configsets`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --clusterid
    required    string    query    Cluster ID
  --limit
    optional    integer    query    The number of records allowed on each page when the list is queried by page. The default value is **-1**.
  --offset
    optional    integer    query    Start offset when the list is queried by page. The default value is **0**.
  --order
    optional    string    query    Sorting order when the list is queried by page. The value can be **desc** or **asc**. The default value is **desc**.
    - **desc**: descending order
    - **asc**: ascending order
  --order_by
    optional    string    query    Sorting parameter when the list is queried by page. The value can be **create_at** or **update_at**. The default value is **create_at**.
    - **create_at**: sorting by creation time
    - **update_at**: sorting by update time
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud UCS ListConfigSets --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud UCS ListConfigSets --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "clusterid": "value",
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
hcloud UCS ListConfigSets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  items.[N].uid
    string    Configuration set UID
  items.[N].name
    string    Configuration set name
  items.[N].namespace
    string    Namespace
  items.[N].configSetType
    string    Configuration set type
  items.[N].repoName
    string    Repository name
  items.[N].bucket
    object    Basic bucket information
  items.[N].helmChart
    object    Basic information about a Helm chart
  items.[N].gitRepository.metadata.name
    string    Repository name
  items.[N].gitRepository.metadata.namespace
    string    Namespace
  items.[N].gitRepository.metadata.uid
    string    UID
  items.[N].gitRepository.metadata.resourceVersion
    string    Internal version ID of a resource. It is used for concurrency control.
  items.[N].gitRepository.metadata.generation
    integer    Generation of the desired resource state. The value increases each time the **spec** is modified.
  items.[N].gitRepository.metadata.creationTimestamp
    string    Creation time
  items.[N].gitRepository.metadata.finalizers.[N]
    array<string>    Cleanup operations before the deletion
  items.[N].gitRepository.metadata.managedFields.[N].manager
    string    Manager name
  items.[N].gitRepository.metadata.managedFields.[N].operation
    string    Operation type that causes this entry being created. The value can only be **Apply** or **Update**.
  items.[N].gitRepository.metadata.managedFields.[N].apiVersion
    string    Resource API version used by a manager for defining fields
  items.[N].gitRepository.metadata.managedFields.[N].time
    string    Timestamp when this entry was created or last updated
  items.[N].gitRepository.metadata.managedFields.[N].fieldsType
    string    Field structure format. The value is fixed at "FieldsV1".
  items.[N].gitRepository.metadata.managedFields.[N].fieldsV1
    object    Information about the managed fields
  items.[N].gitRepository.spec.url
    string    Git repository address
  items.[N].gitRepository.spec.ref.branch
    string    Git branch to be checked out. If no other fields are defined, the **master** branch is checked out by default.
  items.[N].gitRepository.spec.secretRef.name
    string    Referent name
  items.[N].gitRepository.spec.interval
    string    Interval for periodically checking repository updates. For example, **1m** indicates 1 minute.
  items.[N].gitRepository.spec.timeout
    string    Timeout duration for Git operations (such as clone). The default value is 60 seconds.
  items.[N].gitRepository.status.observedGeneration
    integer    Version of the GitRepository processed by the controller last time
  items.[N].gitRepository.status.conditions.[N]
    array<object>    Current GitRepository condition set, which includes different states of an object
  items.[N].gitRepository.status.artifact.path
    string    Relative file path of the artifact
  items.[N].gitRepository.status.artifact.url
    string    HTTP address, which can be used to download or access the artifact content
  items.[N].gitRepository.status.artifact.revision
    string    Version identifier
  items.[N].gitRepository.status.artifact.digest
    string    File digest, in the format of <algorithm>:<check-value>
  items.[N].gitRepository.status.artifact.lastUpdateTime
    string    Last update time
  items.[N].gitRepository.status.artifact.size
    integer    File size, in bytes
  items.[N].helmRepository
    object    Helm repository information such as its definition and status
  items.[N].repoStatus
    string    Repository status
  items.[N].helmRelease
    object    Release configuration and status of a Helm chart
  items.[N].kustomization.metadata.name
    string    Kustomization name
  items.[N].kustomization.metadata.namespace
    string    Namespace
  items.[N].kustomization.metadata.uid
    string    UID
  items.[N].kustomization.metadata.resourceVersion
    string    Internal version ID of a resource. It is used for concurrency control.
  items.[N].kustomization.metadata.generation
    integer    Generation of the desired resource state. The value increases each time the **spec** is modified.
  items.[N].kustomization.metadata.creationTimestamp
    string    Creation time
  items.[N].kustomization.metadata.finalizers.[N]
    array<string>    Cleanup operations before the deletion
  items.[N].kustomization.spec.path
    string    Path of the **kustomization.yaml** file
  items.[N].kustomization.spec.interval
    string    Interval at which the controller executes kustomization synchronization and verification
  items.[N].kustomization.spec.timeout
    string    Timeout for the verification, application, and health check operations
  items.[N].kustomization.spec.sourceRef.kind
    string    Type of the referent. The value must be **OCIRepository**, **GitRepository**, or **Bucket**.
  items.[N].kustomization.spec.sourceRef.name
    string    Referent name
  items.[N].kustomization.spec.targetNamespace
    string    Namespace to be set or overridden in the **kustomization.yaml** file
  items.[N].kustomization.spec.prune
    boolean    Whether to enable garbage collection
  items.[N].kustomization.status.observedGeneration
    integer    Last reconciled generation, which identifies the object generation processed by the controller
  items.[N].kustomization.status.conditions.[N]
    array<object>    Status condition list of the current object
  items.[N].kustomization.status.lastAttemptedRevision
    string    Revision of the last reconciliation attempt
  items.[N].configSetStatus
    string    Configuration set status
  items.[N].clusterInfo.clusterID
    string    Cluster ID
  items.[N].clusterInfo.clusterName
    string    Cluster name
  items.[N].clusterInfo.clusterPath
    string    Cluster path
  items.[N].secretInfo.authMode
    string    Authentication mode
  items.[N].secretInfo.secret
    object    Secret that stores the authentication credential
  total
    integer    Total number of configuration sets that meet the search criteria
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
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
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
