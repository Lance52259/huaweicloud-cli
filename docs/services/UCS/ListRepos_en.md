# ListRepos

This API is used to obtain the repository source list.

- Service: UCS (UCS)
- API Version: v1
- Request: `GET /v1/configsets/repos`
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

Run `hcloud UCS ListRepos --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud UCS ListRepos --skeleton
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
hcloud UCS ListRepos --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  items.[N].uid
    string    Repository UID
  items.[N].name
    string    Repository name
  items.[N].repoType
    string    Repository type. The value can be **Bucket**, **HelmChart**, **GitRepository**, or **HelmRepository**. Currently, only **GitRepository** is supported.
  items.[N].namespace
    string    Namespace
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
  items.[N].repoStatus
    string    Repository status. The value can be **Health**, **Failed**, **Unknown**, or **Progressing**.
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
    integer    Total number of records on all pages
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "clusterInfo": {},
      "gitRepository": {
        "metadata": {
          "creationTimestamp": "2023-03-16T07:58:56Z",
          "finalizers": [
            "finalizers.fluxcd.io"
          ],
          "generation": 1,
          "managedFields": [
            {
              "apiVersion": "source.toolkit.fluxcd.io/v1beta2",
              "fieldsType": "FieldsV1",
              "fieldsV1": {
                "f:spec": {
                  ".": {},
                  "f:gitImplementation": {},
                  "f:interval": {},
                  "f:ref": {
                    ".": {},
                    "f:branch": {}
                  },
                  "f:secretRef": {
                    ".": {},
                    "f:name": {}
                  },
                  "f:timeout": {},
                  "f:url": {}
                }
              },
              "manager": "Go-http-client",
              "operation": "Update",
              "time": "2023-03-16T07:58:56Z"
            },
            {
              "apiVersion": "source.toolkit.fluxcd.io/v1beta2",
              "fieldsType": "FieldsV1",
              "fieldsV1": {
                "f:metadata": {
                  "f:finalizers": {
                    ".": {},
                    "v:\"finalizers.fluxcd.io\"": {}
                  }
                },
                "f:status": {
                  "f:conditions": {}
                }
              },
              "manager": "source-controller",
              "operation": "Update",
              "time": "2023-03-16T07:59:12Z"
            }
          ],
          "name": "official-podinfo-repo-06",
          "namespace": "default",
          "resourceVersion": "726499",
          "uid": "2ee7be10-8a01-4f10-ae85-e84dd46146eb"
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
          "url": "https://github.com/GitHubxsy/podinfo"
        },
        "status": {
          "conditions": [
            {
              "lastTransitionTime": "2023-03-16T07:58:56Z",
              "message": "no artifact for resource in storage",
              "observedGeneration": 1,
              "reason": "NoArtifact",
              "status": "True",
              "type": "Reconciling"
            },
            {
              "lastTransitionTime": "2023-03-16T08:14:23Z",
              "message": "failed to checkout and determine revision: unable to fetch-connect to remote 'https://github.com/GitHubxsy/podinfo': Get \"https://github.com/GitHubxsy/podinfo/info/refs?service=git-upload-pack\": dial tcp: lookup github.com on 10.247.3.10:53: read udp 172.17.0.16:60193-\u003e10.247.3.10:53: i/o timeout",
              "observedGeneration": 1,
              "reason": "GitOperationFailed",
              "status": "False",
              "type": "Ready"
            },
            {
              "lastTransitionTime": "2023-03-16T08:14:23Z",
              "message": "failed to checkout and determine revision: unable to fetch-connect to remote 'https://github.com/GitHubxsy/podinfo': Get \"https://github.com/GitHubxsy/podinfo/info/refs?service=git-upload-pack\": dial tcp: lookup github.com on 10.247.3.10:53: read udp 172.17.0.16:60193-\u003e10.247.3.10:53: i/o timeout",
              "observedGeneration": 1,
              "reason": "GitOperationFailed",
              "status": "True",
              "type": "FetchFailed"
            }
          ],
          "observedGeneration": -1
        }
      },
      "name": "official-podinfo-repo-06",
      "namespace": "default",
      "repoType": "GitRepository",
      "secretInfo": {}
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
