# readMetricsV1beta1NamespacedPodMetrics

This API is used to obtain metrics of a specified pod in a specified namespace.

- Service: CCI (CCI)
- API Version: v1
- Request: `GET /apis/metrics.k8s.io/v1beta1/namespaces/{{namespace}}/pods/{{name}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --name
    required    string    path    name of the PodMetrics
  --namespace
    required    string    path    object name and auth scope, such as for teams and projects
  --pretty
    optional    string    query    If 'true', then the output is pretty printed.
```

## Examples

```bash
hcloud CCI readMetricsV1beta1NamespacedPodMetrics/v1 --cli-profile=profileName --name=value --namespace=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  apiVersion
    string    APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/api-conventions.md#resources
  containers.[N].name
    string    Container name corresponding to the one from pod.spec.containers.
  containers.[N].usage.{*}
    string    The memory usage is the memory working set.
  kind
    string    Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/api-conventions.md#types-kinds
  metadata.annotations.{*}
    string    Annotations is an unstructured key value map stored with a resource that may be set by external tools to store and retrieve arbitrary metadata. They are not queryable and should be preserved when modifying objects. More info: http://kubernetes.io/docs/user-guide/annotations
  metadata.clusterName
    string    The name of the cluster which the object belongs to. This isused to distinguish resources with same name and namespace in differentclusters. This field is not set anywhere right now and apiserver is goingto ignore it if set in create or update request.
  metadata.creationTimestamp
    string    Time is a wrapper around time.Time which supports correct marshalingto YAML and JSON. Wrappers are provided for many of the factory methods thatthe time package offers.
  metadata.deletionGracePeriodSeconds
    integer    Number of seconds allowed for this object to gracefully terminatebefore it will be removed from the system. Only set when deletionTimestampis also set. May only be shortened. Read-only.
  metadata.deletionTimestamp
    string    Time is a wrapper around time.Time which supports correct marshalingto YAML and JSON. Wrappers are provided for many of the factory methods thatthe time package offers.
  metadata.finalizers.[N]
    array<string>    Must be empty before the object is deleted from the registry.Each entry is an identifier for the responsible component that will removethe entry from the list. If the deletionTimestamp of the object is non-nil,entries in this list can only be removed.
  metadata.generateName
    string    GenerateName is an optional prefix, used by the server, to generate a unique name ONLY IF the Name field has not been provided. If this field is used, the name returned to the client will be different than the name passed. This value will also be combined with a unique suffix. The provided value has the same validation rules as the Name field, and may be truncated by the length of the suffix required to make the value unique on the server.
    
    If this field is specified and the generated name exists, the server will NOT return a 409 - instead, it will either return 201 Created or 500 with Reason ServerTimeout indicating a unique name could not be found in the time allotted, and the client should retry (optionally after the time indicated in the Retry-After header).
    
    Applied only if Name is not specified. More info: https://git.k8s.io/community/contributors/devel/api-conventions.md#idempotency
  metadata.generation
    integer    A sequence number representing a specific generation of the desiredstate. Populated by the system. Read-only.
  metadata.initializers.pending.[N].name
    string    name of the process that is responsible for initializing thisobject.
  metadata.initializers.result.apiVersion
    string    APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/api-conventions.md#resources
  metadata.initializers.result.code
    integer    Suggested HTTP return code for this status, 0 if not set.
  metadata.initializers.result.details.causes.[N].field
    string    The field of the resource that has caused this error, as named by its JSON serialization. May include dot and postfix notation for nested attributes. Arrays are zero-indexed.  Fields may appear more than once in an array of causes due to fields having multiple errors. Optional.
    
    Examples:
      "name" - the field "name" on the current resource
      "items[0].name" - the field "name" on the first array entry in "items"
  metadata.initializers.result.details.causes.[N].message
    string    A human-readable description of the cause of the error. Thisfield may be presented as-is to a reader.
  metadata.initializers.result.details.causes.[N].reason
    string    A machine-readable description of the cause of the error. Ifthis value is empty there is no information available.
  metadata.initializers.result.details.group
    string    The group attribute of the resource associated with the statusStatusReason.
  metadata.initializers.result.details.kind
    string    The kind attribute of the resource associated with the status StatusReason. On some operations may differ from the requested resource Kind. More info: https://git.k8s.io/community/contributors/devel/api-conventions.md#types-kinds
  metadata.initializers.result.details.name
    string    The name attribute of the resource associated with the statusStatusReason (when there is a single name which can be described).
  metadata.initializers.result.details.retryAfterSeconds
    integer    If specified, the time in seconds before the operation shouldbe retried. Some errors may indicate the client must take an alternate action- for those errors this field may indicate how long to wait before takingthe alternate action.
  metadata.initializers.result.details.uid
    string    UID of the resource. (when there is a single resource which can be described). More info: http://kubernetes.io/docs/user-guide/identifiers#uids
  metadata.initializers.result.kind
    string    Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/api-conventions.md#types-kinds
  metadata.initializers.result.message
    string    A human-readable description of the status of this operation.
  metadata.initializers.result.metadata.continue
    string    continue may be set if the user set a limit on the number ofitems returned, and indicates that the server has more data available. Thevalue is opaque and may be used to issue another request to the endpointthat served this list to retrieve the next set of available objects. Continuinga consistent list may not be possible if the server configuration has changedor more than a few minutes have passed. The resourceVersion field returnedwhen using this continue value will be identical to the value in the firstresponse, unless you have received this token from an error message.
  metadata.initializers.result.metadata.resourceVersion
    string    String that identifies the server's internal version of this object that can be used by clients to determine when objects have changed. Value must be treated as opaque by clients and passed unmodified back to the server. Populated by the system. Read-only. More info: https://git.k8s.io/community/contributors/devel/api-conventions.md#concurrency-control-and-consistency
  metadata.initializers.result.metadata.selfLink
    string    selfLink is a URL representing this object. Populated by thesystem. Read-only.
  metadata.initializers.result.reason
    string    A machine-readable description of why this operation is in the"Failure" status. If this value is empty there is no information available.A Reason clarifies an HTTP status code but does not override it.
  metadata.initializers.result.status
    string    Status of the operation. One of: "Success" or "Failure". More info: https://git.k8s.io/community/contributors/devel/api-conventions.md#spec-and-status
  metadata.labels.{*}
    string    Map of string keys and values that can be used to organize and categorize (scope and select) objects. May match selectors of replication controllers and services. More info: http://kubernetes.io/docs/user-guide/labels
  metadata.managedFields.[N].apiVersion
    string    APIVersion defines the version of this resource that this fieldset applies to. The format is "group/version" just like the top-level APIVersionfield. It is necessary to track the version of a field set because it cannotbe automatically converted.
  metadata.managedFields.[N].fields
    object    Fields stores a set of fields in a data structure like a Trie. To understand how this is used, see: https://github.com/kubernetes-sigs/structured-merge-diff
  metadata.managedFields.[N].manager
    string    Manager is an identifier of the workflow managing these fields.
  metadata.managedFields.[N].operation
    string    Operation is the type of operation which lead to this ManagedFieldsEntrybeing created. The only valid values for this field are 'Apply' and 'Update'.
  metadata.managedFields.[N].time
    string    Time is a wrapper around time.Time which supports correct marshalingto YAML and JSON. Wrappers are provided for many of the factory methods thatthe time package offers.
  metadata.name
    string    Name must be unique within a namespace. Is required when creating resources, although some resources may allow a client to request the generation of an appropriate name automatically. Name is primarily intended for creation idempotence and configuration definition. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/identifiers#names
  metadata.namespace
    string    Namespace defines the space within each name must be unique. An empty namespace is equivalent to the "default" namespace, but "default" is the canonical representation. Not all objects are required to be scoped to a namespace - the value of this field for those objects will be empty.
    
    Must be a DNS_LABEL. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/namespaces
  metadata.ownerReferences.[N].apiVersion
    string    API version of the referent.
  metadata.ownerReferences.[N].blockOwnerDeletion
    boolean    If true, AND if the owner has the "foregroundDeletion" finalizer,then the owner cannot be deleted from the key-value store until this referenceis removed. Defaults to false. To set this field, a user needs "delete"permission of the owner, otherwise 422 (Unprocessable Entity) will be returned.
  metadata.ownerReferences.[N].controller
    boolean    If true, this reference points to the managing controller.
  metadata.ownerReferences.[N].kind
    string    Kind of the referent. More info: https://git.k8s.io/community/contributors/devel/api-conventions.md#types-kinds
  metadata.ownerReferences.[N].name
    string    Name of the referent. More info: http://kubernetes.io/docs/user-guide/identifiers#names
  metadata.ownerReferences.[N].uid
    string    UID of the referent. More info: http://kubernetes.io/docs/user-guide/identifiers#uids
  metadata.resourceVersion
    string    An opaque value that represents the internal version of this object that can be used by clients to determine when objects have changed. May be used for optimistic concurrency, change detection, and the watch operation on a resource or set of resources. Clients must treat these values as opaque and passed unmodified back to the server. They may only be valid for a particular resource or set of resources.
    
    Populated by the system. Read-only. Value must be treated as opaque by clients and . More info: https://git.k8s.io/community/contributors/devel/api-conventions.md#concurrency-control-and-consistency
  metadata.selfLink
    string    SelfLink is a URL representing this object. Populated by thesystem. Read-only.
  metadata.uid
    string    UID is the unique in time and space value for this object. It is typically generated by the server on successful creation of a resource and is not allowed to change on PUT operations.
    
    Populated by the system. Read-only. More info: http://kubernetes.io/docs/user-guide/identifiers#uids
  timestamp
    string    Time is a wrapper around time.Time which supports correct marshalingto YAML and JSON. Wrappers are provided for many of the factory methods thatthe time package offers.
  window
    string    Duration is a wrapper around time.Duration which supports correctmarshaling to YAML and JSON. In particular, it marshals into strings, whichcan be used as map keys in json.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "metrics.k8s.io/v1beta1",
  "containers": [
    {
      "name": "container-0",
      "usage": {
        "cpu": "353450n",
        "cpu_accumulated": "127810375798n",
        "memory": "1560Ki",
        "memory_rss": "284Ki",
        "memory_usage": "1824Ki"
      }
    }
  ],
  "kind": "PodMetrics",
  "metadata": {
    "creationTimestamp": "2023-03-28T11:28:23Z",
    "name": "cci-deployment-20233231-6c8d7f74f7-2t6k5",
    "namespace": "cci-namespace-13238101",
    "selfLink": "/apis/metrics.k8s.io/v1beta1/namespaces/cci-namespace-13238101/pods/cci-deployment-20233231-6c8d7f74f7-2t6k5"
  },
  "timestamp": "2023-03-28T11:28:02Z",
  "window": "30s"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
