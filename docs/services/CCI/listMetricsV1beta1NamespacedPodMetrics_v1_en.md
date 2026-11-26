# listMetricsV1beta1NamespacedPodMetrics

This API is used to obtain metrics of all pods in a specified namespace.

- Service: CCI (CCI)
- API Version: v1
- Request: `GET /apis/metrics.k8s.io/v1beta1/namespaces/{{namespace}}/pods`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --namespace
    required    string    path    object name and auth scope, such as for teams and projects
  --allowWatchBookmarks
    optional    boolean    query    allowWatchBookmarks requests watch events with type "BOOKMARK".Servers that do not implement bookmarks may ignore this flag and bookmarksare sent at the server's discretion. Clients should not assume bookmarks arereturned at any specific interval, nor may they assume the server will sendany BOOKMARK event during a session. If this is not a watch, this field isignored. If the feature gate WatchBookmarks is not enabled in apiserver, thisfield is ignored.
  --continue
    optional    string    query    The continue option should be set when retrieving more results from the server. Since this value is server defined, clients may only use the continue value from a previous query result with identical query parameters (except for the value of continue) and the server may reject a continue value it does not recognize. If the specified continue value is no longer valid whether due to expiration (generally five to fifteen minutes) or a configuration change on the server, the server will respond with a 410 ResourceExpired error together with a continue token. If the client needs a consistent list, it must restart their list without the continue field. Otherwise, the client may send another list request with the token received with the 410 error, the server will respond with a list starting from the next key, but from the latest snapshot, which is inconsistent from the previous list results - objects that are created, modified, or deleted after the first list request will be included in the response, as long as their keys are after the "next key".
    
    This field is not supported when watch is true. Clients may start a watch from the last resourceVersion value returned by the server and not miss any modifications.
  --fieldSelector
    optional    string    query    A selector to restrict the list of returned objects by their fields.Defaults to everything.
  --labelSelector
    optional    string    query    A selector to restrict the list of returned objects by their labels.Defaults to everything.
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
    optional    integer    query    Timeout for the list/watch call. This limits the duration of thecall, regardless of any activity or inactivity.
  --watch
    optional    boolean    query    Watch for changes to the described resources and return them asa stream of add, update, and remove notifications. Specify resourceVersion.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCI listMetricsV1beta1NamespacedPodMetrics/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCI listMetricsV1beta1NamespacedPodMetrics/v1 --skeleton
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
hcloud CCI listMetricsV1beta1NamespacedPodMetrics/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  apiVersion
    string    APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/api-conventions.md#resources
  items.[N].apiVersion
    string    APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/api-conventions.md#resources
  items.[N].containers.[N].name
    string    Container name corresponding to the one from pod.spec.containers.
  items.[N].containers.[N].usage.{*}
    string    The memory usage is the memory working set.
  items.[N].kind
    string    Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/api-conventions.md#types-kinds
  items.[N].metadata.annotations.{*}
    string    Annotations is an unstructured key value map stored with a resource that may be set by external tools to store and retrieve arbitrary metadata. They are not queryable and should be preserved when modifying objects. More info: http://kubernetes.io/docs/user-guide/annotations
  items.[N].metadata.clusterName
    string    The name of the cluster which the object belongs to. This isused to distinguish resources with same name and namespace in differentclusters. This field is not set anywhere right now and apiserver is goingto ignore it if set in create or update request.
  items.[N].metadata.creationTimestamp
    string    Time is a wrapper around time.Time which supports correct marshalingto YAML and JSON. Wrappers are provided for many of the factory methods thatthe time package offers.
  items.[N].metadata.deletionGracePeriodSeconds
    integer    Number of seconds allowed for this object to gracefully terminatebefore it will be removed from the system. Only set when deletionTimestampis also set. May only be shortened. Read-only.
  items.[N].metadata.deletionTimestamp
    string    Time is a wrapper around time.Time which supports correct marshalingto YAML and JSON. Wrappers are provided for many of the factory methods thatthe time package offers.
  items.[N].metadata.finalizers.[N]
    array<string>    Must be empty before the object is deleted from the registry.Each entry is an identifier for the responsible component that will removethe entry from the list. If the deletionTimestamp of the object is non-nil,entries in this list can only be removed.
  items.[N].metadata.generateName
    string    GenerateName is an optional prefix, used by the server, to generate a unique name ONLY IF the Name field has not been provided. If this field is used, the name returned to the client will be different than the name passed. This value will also be combined with a unique suffix. The provided value has the same validation rules as the Name field, and may be truncated by the length of the suffix required to make the value unique on the server.
    
    If this field is specified and the generated name exists, the server will NOT return a 409 - instead, it will either return 201 Created or 500 with Reason ServerTimeout indicating a unique name could not be found in the time allotted, and the client should retry (optionally after the time indicated in the Retry-After header).
    
    Applied only if Name is not specified. More info: https://git.k8s.io/community/contributors/devel/api-conventions.md#idempotency
  items.[N].metadata.generation
    integer    A sequence number representing a specific generation of the desiredstate. Populated by the system. Read-only.
  items.[N].metadata.initializers.pending.[N].name
    string    name of the process that is responsible for initializing thisobject.
  items.[N].metadata.initializers.result.apiVersion
    string    APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/api-conventions.md#resources
  items.[N].metadata.initializers.result.code
    integer    Suggested HTTP return code for this status, 0 if not set.
  items.[N].metadata.initializers.result.details.causes.[N].field
    string    The field of the resource that has caused this error, as named by its JSON serialization. May include dot and postfix notation for nested attributes. Arrays are zero-indexed.  Fields may appear more than once in an array of causes due to fields having multiple errors. Optional.
    
    Examples:
      "name" - the field "name" on the current resource
      "items[0].name" - the field "name" on the first array entry in "items"
  items.[N].metadata.initializers.result.details.causes.[N].message
    string    A human-readable description of the cause of the error. Thisfield may be presented as-is to a reader.
  items.[N].metadata.initializers.result.details.causes.[N].reason
    string    A machine-readable description of the cause of the error. Ifthis value is empty there is no information available.
  items.[N].metadata.initializers.result.details.group
    string    The group attribute of the resource associated with the statusStatusReason.
  items.[N].metadata.initializers.result.details.kind
    string    The kind attribute of the resource associated with the status StatusReason. On some operations may differ from the requested resource Kind. More info: https://git.k8s.io/community/contributors/devel/api-conventions.md#types-kinds
  items.[N].metadata.initializers.result.details.name
    string    The name attribute of the resource associated with the statusStatusReason (when there is a single name which can be described).
  items.[N].metadata.initializers.result.details.retryAfterSeconds
    integer    If specified, the time in seconds before the operation shouldbe retried. Some errors may indicate the client must take an alternate action- for those errors this field may indicate how long to wait before takingthe alternate action.
  items.[N].metadata.initializers.result.details.uid
    string    UID of the resource. (when there is a single resource which can be described). More info: http://kubernetes.io/docs/user-guide/identifiers#uids
  items.[N].metadata.initializers.result.kind
    string    Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/api-conventions.md#types-kinds
  items.[N].metadata.initializers.result.message
    string    A human-readable description of the status of this operation.
  items.[N].metadata.initializers.result.metadata.continue
    string    continue may be set if the user set a limit on the number ofitems returned, and indicates that the server has more data available. Thevalue is opaque and may be used to issue another request to the endpointthat served this list to retrieve the next set of available objects. Continuinga consistent list may not be possible if the server configuration has changedor more than a few minutes have passed. The resourceVersion field returnedwhen using this continue value will be identical to the value in the firstresponse, unless you have received this token from an error message.
  items.[N].metadata.initializers.result.metadata.resourceVersion
    string    String that identifies the server's internal version of this object that can be used by clients to determine when objects have changed. Value must be treated as opaque by clients and passed unmodified back to the server. Populated by the system. Read-only. More info: https://git.k8s.io/community/contributors/devel/api-conventions.md#concurrency-control-and-consistency
  items.[N].metadata.initializers.result.metadata.selfLink
    string    selfLink is a URL representing this object. Populated by thesystem. Read-only.
  items.[N].metadata.initializers.result.reason
    string    A machine-readable description of why this operation is in the"Failure" status. If this value is empty there is no information available.A Reason clarifies an HTTP status code but does not override it.
  items.[N].metadata.initializers.result.status
    string    Status of the operation. One of: "Success" or "Failure". More info: https://git.k8s.io/community/contributors/devel/api-conventions.md#spec-and-status
  items.[N].metadata.labels.{*}
    string    Map of string keys and values that can be used to organize and categorize (scope and select) objects. May match selectors of replication controllers and services. More info: http://kubernetes.io/docs/user-guide/labels
  items.[N].metadata.managedFields.[N].apiVersion
    string    APIVersion defines the version of this resource that this fieldset applies to. The format is "group/version" just like the top-level APIVersionfield. It is necessary to track the version of a field set because it cannotbe automatically converted.
  items.[N].metadata.managedFields.[N].fields
    object    Fields stores a set of fields in a data structure like a Trie. To understand how this is used, see: https://github.com/kubernetes-sigs/structured-merge-diff
  items.[N].metadata.managedFields.[N].manager
    string    Manager is an identifier of the workflow managing these fields.
  items.[N].metadata.managedFields.[N].operation
    string    Operation is the type of operation which lead to this ManagedFieldsEntrybeing created. The only valid values for this field are 'Apply' and 'Update'.
  items.[N].metadata.managedFields.[N].time
    string    Time is a wrapper around time.Time which supports correct marshalingto YAML and JSON. Wrappers are provided for many of the factory methods thatthe time package offers.
  items.[N].metadata.name
    string    Name must be unique within a namespace. Is required when creating resources, although some resources may allow a client to request the generation of an appropriate name automatically. Name is primarily intended for creation idempotence and configuration definition. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/identifiers#names
  items.[N].metadata.namespace
    string    Namespace defines the space within each name must be unique. An empty namespace is equivalent to the "default" namespace, but "default" is the canonical representation. Not all objects are required to be scoped to a namespace - the value of this field for those objects will be empty.
    
    Must be a DNS_LABEL. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/namespaces
  items.[N].metadata.ownerReferences.[N].apiVersion
    string    API version of the referent.
  items.[N].metadata.ownerReferences.[N].blockOwnerDeletion
    boolean    If true, AND if the owner has the "foregroundDeletion" finalizer,then the owner cannot be deleted from the key-value store until this referenceis removed. Defaults to false. To set this field, a user needs "delete"permission of the owner, otherwise 422 (Unprocessable Entity) will be returned.
  items.[N].metadata.ownerReferences.[N].controller
    boolean    If true, this reference points to the managing controller.
  items.[N].metadata.ownerReferences.[N].kind
    string    Kind of the referent. More info: https://git.k8s.io/community/contributors/devel/api-conventions.md#types-kinds
  items.[N].metadata.ownerReferences.[N].name
    string    Name of the referent. More info: http://kubernetes.io/docs/user-guide/identifiers#names
  items.[N].metadata.ownerReferences.[N].uid
    string    UID of the referent. More info: http://kubernetes.io/docs/user-guide/identifiers#uids
  items.[N].metadata.resourceVersion
    string    An opaque value that represents the internal version of this object that can be used by clients to determine when objects have changed. May be used for optimistic concurrency, change detection, and the watch operation on a resource or set of resources. Clients must treat these values as opaque and passed unmodified back to the server. They may only be valid for a particular resource or set of resources.
    
    Populated by the system. Read-only. Value must be treated as opaque by clients and . More info: https://git.k8s.io/community/contributors/devel/api-conventions.md#concurrency-control-and-consistency
  items.[N].metadata.selfLink
    string    SelfLink is a URL representing this object. Populated by thesystem. Read-only.
  items.[N].metadata.uid
    string    UID is the unique in time and space value for this object. It is typically generated by the server on successful creation of a resource and is not allowed to change on PUT operations.
    
    Populated by the system. Read-only. More info: http://kubernetes.io/docs/user-guide/identifiers#uids
  items.[N].timestamp
    string    Time is a wrapper around time.Time which supports correct marshalingto YAML and JSON. Wrappers are provided for many of the factory methods thatthe time package offers.
  items.[N].window
    string    Duration is a wrapper around time.Duration which supports correctmarshaling to YAML and JSON. In particular, it marshals into strings, whichcan be used as map keys in json.
  kind
    string    Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/api-conventions.md#types-kinds
  metadata.continue
    string    continue may be set if the user set a limit on the number ofitems returned, and indicates that the server has more data available. Thevalue is opaque and may be used to issue another request to the endpointthat served this list to retrieve the next set of available objects. Continuinga consistent list may not be possible if the server configuration has changedor more than a few minutes have passed. The resourceVersion field returnedwhen using this continue value will be identical to the value in the firstresponse, unless you have received this token from an error message.
  metadata.resourceVersion
    string    String that identifies the server's internal version of this object that can be used by clients to determine when objects have changed. Value must be treated as opaque by clients and passed unmodified back to the server. Populated by the system. Read-only. More info: https://git.k8s.io/community/contributors/devel/api-conventions.md#concurrency-control-and-consistency
  metadata.selfLink
    string    selfLink is a URL representing this object. Populated by thesystem. Read-only.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "metrics.k8s.io/v1beta1",
  "items": [
    {
      "containers": [
        {
          "name": "container-0",
          "usage": {
            "cpu": "374598n",
            "cpu_accumulated": "127739654828n",
            "memory": "1540Ki",
            "memory_rss": "284Ki",
            "memory_usage": "1804Ki"
          }
        }
      ],
      "metadata": {
        "creationTimestamp": "2023-03-28T11:24:34Z",
        "name": "cci-deployment-20233231-6c8d7f74f7-2t6k5",
        "namespace": "cci-namespace-13238101",
        "selfLink": "/apis/metrics.k8s.io/v1beta1/namespaces/cci-namespace-13238101/pods/cci-deployment-20233231-6c8d7f74f7-2t6k5"
      },
      "timestamp": "2023-03-28T11:24:19Z",
      "window": "30s"
    },
    {
      "containers": [
        {
          "name": "container-0",
          "usage": {
            "cpu": "0",
            "cpu_accumulated": "75422933n",
            "memory": "6236Ki",
            "memory_rss": "1644Ki",
            "memory_usage": "12308Ki"
          }
        }
      ],
      "metadata": {
        "creationTimestamp": "2023-03-28T11:24:34Z",
        "name": "cci-deployment-687-1678883958925-599b74469b-7bmqh",
        "namespace": "cci-namespace-13238101",
        "selfLink": "/apis/metrics.k8s.io/v1beta1/namespaces/cci-namespace-13238101/pods/cci-deployment-687-1678883958925-599b74469b-7bmqh"
      },
      "timestamp": "2023-03-28T11:24:15Z",
      "window": "30s"
    }
  ],
  "kind": "PodMetricsList",
  "metadata": {
    "selfLink": "/apis/metrics.k8s.io/v1beta1/namespaces/cci-namespace-13238101/pods"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
