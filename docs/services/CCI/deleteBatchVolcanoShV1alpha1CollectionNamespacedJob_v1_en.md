# deleteBatchVolcanoShV1alpha1CollectionNamespacedJob

This API is used to delete all Volcano jobs in a specified namespace.

- Service: CCI (CCI)
- API Version: v1
- Request: `DELETE /apis/batch.volcano.sh/v1alpha1/namespaces/{{namespace}}/jobs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --namespace
    required    string    path    object name and auth scope, such as for teams and projects
  --allowWatchBookmarks
    optional    boolean    query    allowWatchBookmarks requests watch events with type "BOOKMARK".Servers that do not implement bookmarks may ignore this flag and bookmarksare sent at the server's discretion. Clients should not assume bookmarksare returned at any specific interval, nor may they assume the server willsend any BOOKMARK event during a session. If this is not a watch, this fieldis ignored. If the feature gate WatchBookmarks is not enabled in apiserver,this field is ignored.
  --continue
    optional    string    query    The continue option should be set when retrieving more results from the server. Since this value is server defined, clients may only use the continue value from a previous query result with identical query parameters (except for the value of continue) and the server may reject a continue value it does not recognize. If the specified continue value is no longer valid whether due to expiration (generally five to fifteen minutes) or a configuration change on the server, the server will respond with a 410 ResourceExpired error together with a continue token. If the client needs a consistent list, it must restart their list without the continue field. Otherwise, the client may send another list request with the token received with the 410 error, the server will respond with a list starting from the next key, but from the latest snapshot, which is inconsistent from the previous list results - objects that are created, modified, or deleted after the first list request will be included in the response, as long as their keys are after the "next key".
    
    This field is not supported when watch is true. Clients may start a watch from the last resourceVersion value returned by the server and not miss any modifications.
  --fieldSelector
    optional    string    query    A selector to restrict the list of returned objects by theirfields. Defaults to everything.
  --labelSelector
    optional    string    query    A selector to restrict the list of returned objects by theirlabels. Defaults to everything.
  --limit
    optional    integer    query    limit is a maximum number of responses to return for a list call. If more items exist, the server will set the `continue` field on the list metadata to a value that can be used with the same initial query to retrieve the next set of results. Setting a limit may return fewer than the requested amount of items (up to zero items) in the event all requested objects are filtered out and clients should only use the presence of the continue field to determine whether more results are available. Servers may choose not to support the limit argument and will return all of the available results. If limit is specified and the continue field is empty, clients may assume that no more results are available. This field is not supported if watch is true.
    
    The server guarantees that the objects returned when using continue will be identical to issuing a single list call without a limit - that is, no objects created, modified, or deleted after the first request is issued will be included in any subsequent continued requests. This is sometimes referred to as a consistent snapshot, and ensures that a client that is using limit to receive smaller chunks of a very large result can ensure they see all possible objects. If objects are updated during a chunked list the version of the object that was present at the time the first list result was calculated is returned.
  --pretty
    optional    string    query    If 'true', then the output is pretty printed.
  --resourceVersion
    optional    string    query    resourceVersion sets a constraint on what resource versions a request may be served from. See https://kubernetes.io/docs/reference/using-api/api-concepts/#resource-versions for details.
    
    Defaults to unset
  --resourceVersionMatch
    optional    string    query    resourceVersionMatch determines how resourceVersion is applied to list calls. It is highly recommended that resourceVersionMatch be set for list calls where resourceVersion is set See https://kubernetes.io/docs/reference/using-api/api-concepts/#resource-versions for details.
    
    Defaults to unset
  --timeoutSeconds
    optional    integer    query    Timeout for the list/watch call. This limits the duration ofthe call, regardless of any activity or inactivity.
  --watch
    optional    boolean    query    Watch for changes to the described resources and return themas a stream of add, update, and remove notifications. Specify resourceVersion.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCI deleteBatchVolcanoShV1alpha1CollectionNamespacedJob/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCI deleteBatchVolcanoShV1alpha1CollectionNamespacedJob/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "namespace": "value"
  },
  "query": {
    "allowWatchBookmarks": true,
    "continue": "value",
    "fieldSelector": "value",
    "labelSelector": "value",
    "limit": 1,
    "pretty": "value",
    "resourceVersion": "value",
    "resourceVersionMatch": "value",
    "timeoutSeconds": 1,
    "watch": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CCI deleteBatchVolcanoShV1alpha1CollectionNamespacedJob/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  apiVersion
    string    APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources
  code
    integer    Suggested HTTP return code for this status, 0 if not set.
  details.causes.[N].field
    string    The field of the resource that has caused this error, as named by its JSON serialization. May include dot and postfix notation for nested attributes. Arrays are zero-indexed.  Fields may appear more than once in an array of causes due to fields having multiple errors. Optional.
    
    Examples:
      "name" - the field "name" on the current resource
      "items[0].name" - the field "name" on the first array entry in "items"
  details.causes.[N].message
    string    A human-readable description of the cause of the error. Thisfield may be presented as-is to a reader.
  details.causes.[N].reason
    string    A machine-readable description of the cause of the error. Ifthis value is empty there is no information available.
  details.group
    string    The group attribute of the resource associated with the statusStatusReason.
  details.kind
    string    The kind attribute of the resource associated with the status StatusReason. On some operations may differ from the requested resource Kind. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  details.name
    string    The name attribute of the resource associated with the statusStatusReason (when there is a single name which can be described).
  details.retryAfterSeconds
    integer    If specified, the time in seconds before the operation shouldbe retried. Some errors may indicate the client must take an alternate action- for those errors this field may indicate how long to wait before takingthe alternate action.
  details.uid
    string    UID of the resource. (when there is a single resource which can be described). More info: http://kubernetes.io/docs/user-guide/identifiers#uids
  kind
    string    Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  message
    string    A human-readable description of the status of this operation.
  metadata.continue
    string    continue may be set if the user set a limit on the number ofitems returned, and indicates that the server has more data available. Thevalue is opaque and may be used to issue another request to the endpointthat served this list to retrieve the next set of available objects. Continuinga consistent list may not be possible if the server configuration has changedor more than a few minutes have passed. The resourceVersion field returnedwhen using this continue value will be identical to the value in the firstresponse, unless you have received this token from an error message.
  metadata.remainingItemCount
    integer    remainingItemCount is the number of subsequent items in the listwhich are not included in this list response. If the list request containedlabel or field selectors, then the number of remaining items is unknownand the field will be left unset and omitted during serialization. If thelist is complete (either because it is not chunking or because this is thelast chunk), then there are no more remaining items and this field willbe left unset and omitted during serialization. Servers older than v1.15do not set this field. The intended use of the remainingItemCount is *estimating*the size of a collection. Clients should not rely on the remainingItemCountto be set or to be exact.
  metadata.resourceVersion
    string    String that identifies the server's internal version of this object that can be used by clients to determine when objects have changed. Value must be treated as opaque by clients and passed unmodified back to the server. Populated by the system. Read-only. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#concurrency-control-and-consistency
  metadata.selfLink
    string    selfLink is a URL representing this object. Populated by the system. Read-only.
    
    DEPRECATED Kubernetes will stop propagating this field in 1.20 release and the field is planned to be removed in 1.21 release.
  reason
    string    A machine-readable description of why this operation is in the"Failure" status. If this value is empty there is no information available.A Reason clarifies an HTTP status code but does not override it.
  status
    string    Status of the operation. One of: "Success" or "Failure". More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#spec-and-status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "batch.volcano.sh/v1alpha1",
  "items": [
    {
      "apiVersion": "batch.volcano.sh/v1alpha1",
      "kind": "Job",
      "metadata": {
        "creationTimestamp": "2019-06-26T03:16:26Z",
        "generation": 1,
        "labels": {
          "app": "patchlabel"
        },
        "name": "openmpi-hello-2-com",
        "namespace": "cci-namespace-42263891",
        "resourceVersion": "7695210",
        "selfLink": "/apis/batch.volcano.sh/v1alpha1/namespaces/cci-namespace-42263891/jobs/openmpi-hello-2-com",
        "uid": "c84d86f0-97c0-11e9-9d09-dc9914fb58e0"
      },
      "spec": {
        "minAvailable": 1,
        "plugins": {
          "env": [],
          "ssh": [],
          "svc": []
        },
        "queue": "default",
        "schedulerName": "volcano",
        "tasks": [
          {
            "name": "mpimaster",
            "policies": [
              {
                "action": "CompleteJob",
                "event": "TaskCompleted"
              }
            ],
            "replicas": 1,
            "template": {
              "spec": {
                "containers": [
                  {
                    "command": [
                      "/bin/sh",
                      "-c",
                      "MPI_HOST=`cat /etc/volcano/mpiworker.host | tr \"\\n\" \",\"`;\nmkdir -p /var/run/sshd; /usr/sbin/sshd;\nmpiexec --allow-run-as-root --host ${MPI_HOST} -np 2 mpi_hello_world 003e /home/re"
                    ],
                    "image": "*.*.*.*:20202/l00427178/openmpi-hello:3.28",
                    "name": "mpimaster",
                    "ports": [
                      {
                        "containerPort": 22,
                        "name": "mpijob-port"
                      }
                    ],
                    "resources": {
                      "limits": {
                        "cpu": "250m",
                        "memory": "1Gi"
                      },
                      "requests": {
                        "cpu": "250m",
                        "memory": "1Gi"
                      }
                    },
                    "workingDir": "/home"
                  }
                ],
                "imagePullSecrets": [
                  {
                    "name": "imagepull-secret"
                  }
                ],
                "restartPolicy": "OnFailure"
              }
            }
          },
          {
            "name": "mpiworker",
            "replicas": 2,
            "template": {
              "spec": {
                "containers": [
                  {
                    "command": [
                      "/bin/sh",
                      "-c",
                      "mkdir -p /var/run/sshd; /usr/sbin/sshd -D;"
                    ],
                    "image": "*.*.*.*:20202/l00427178/openmpi-hello:3.28",
                    "name": "mpiworker",
                    "ports": [
                      {
                        "containerPort": 22,
                        "name": "mpijob-port"
                      }
                    ],
                    "resources": {
                      "limits": {
                        "cpu": "250m",
                        "memory": "1Gi"
                      },
                      "requests": {
                        "cpu": "250m",
                        "memory": "1Gi"
                      }
                    },
                    "workingDir": "/home"
                  }
                ],
                "imagePullSecrets": [
                  {
                    "name": "imagepull-secret"
                  }
                ],
                "restartPolicy": "OnFailure"
              }
            }
          }
        ]
      },
      "status": {
        "minAvailable": 1,
        "pending": 3,
        "state": {
          "phase": "Inqueue"
        }
      }
    }
  ],
  "kind": "JobList",
  "metadata": {
    "continue": "",
    "resourceVersion": "7732232",
    "selfLink": "/apis/batch.volcano.sh/v1alpha1/namespaces/cci-namespace-42263891/jobs"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
