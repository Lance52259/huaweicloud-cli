# listBatchVolcanoShV1alpha1NamespacedJob

This API is used to query all Volcano jobs in a specified namespace.

- Service: CCI (CCI)
- API Version: v1
- Request: `GET /apis/batch.volcano.sh/v1alpha1/namespaces/{{namespace}}/jobs`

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

Run `hcloud CCI listBatchVolcanoShV1alpha1NamespacedJob/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCI listBatchVolcanoShV1alpha1NamespacedJob/v1 --skeleton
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
hcloud CCI listBatchVolcanoShV1alpha1NamespacedJob/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  apiVersion
    string    APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources
  items.[N].apiVersion
    string    APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/api-conventions.md#resources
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
    array<string>    Must be empty before the object is deleted from the registry.Each entry is an identifier for the responsible component that will removethe entry from the list. If the deletionTimestamp of the object is non-nil,entries in this list can only be removed. Finalizers may be processed andremoved in any order. Order is NOT enforced because it introduces significantrisk of stuck finalizers. finalizers is a shared field, any actor with permissioncan reorder it. If the finalizer list is processed in order, then this canlead to a situation in which the component responsible for the first finalizerin the list is waiting for a signal (field value, external system, or other)produced by a component responsible for a finalizer later in the list, resultingin a deadlock. Without enforced ordering finalizers are free to order amongstthemselves and are not vulnerable to ordering changes in the list.
  items.[N].metadata.generateName
    string    GenerateName is an optional prefix, used by the server, to generate a unique name ONLY IF the Name field has not been provided. If this field is used, the name returned to the client will be different than the name passed. This value will also be combined with a unique suffix. The provided value has the same validation rules as the Name field, and may be truncated by the length of the suffix required to make the value unique on the server.
    
    If this field is specified and the generated name exists, the server will NOT return a 409 - instead, it will either return 201 Created or 500 with Reason ServerTimeout indicating a unique name could not be found in the time allotted, and the client should retry (optionally after the time indicated in the Retry-After header).
    
    Applied only if Name is not specified. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#idempotency
  items.[N].metadata.generation
    integer    A sequence number representing a specific generation of the desiredstate. Populated by the system. Read-only.
  items.[N].metadata.labels.{*}
    string    Map of string keys and values that can be used to organize and categorize (scope and select) objects. May match selectors of replication controllers and services. More info: http://kubernetes.io/docs/user-guide/labels
  items.[N].metadata.managedFields.[N].apiVersion
    string    APIVersion defines the version of this resource that this fieldset applies to. The format is "group/version" just like the top-level APIVersionfield. It is necessary to track the version of a field set because it cannotbe automatically converted.
  items.[N].metadata.managedFields.[N].fieldsType
    string    FieldsType is the discriminator for the different fields format and version. There is currently only one possible value: "FieldsV1"
  items.[N].metadata.managedFields.[N].fieldsV1
    object    FieldsV1 stores a set of fields in a data structure like a Trie, in JSON format.
    
    Each key is either a '.' representing the field itself, and will always map to an empty set, or a string representing a sub-field or item. The string will follow one of these four formats: 'f:<name>', where <name> is the name of a field in a struct, or key in a map 'v:<value>', where <value> is the exact json formatted value of a list item 'i:<index>', where <index> is position of a item in a list 'k:<keys>', where <keys> is a map of  a list item's key fields to their unique values If a key maps to an empty Fields value, the field that key represents is part of the set.
    
    The exact format is defined in sigs.k8s.io/structured-merge-diff
  items.[N].metadata.managedFields.[N].manager
    string    Manager is an identifier of the workflow managing these fields.
  items.[N].metadata.managedFields.[N].operation
    string    Operation is the type of operation which lead to this ManagedFieldsEntrybeing created. The only valid values for this field are 'Apply' and 'Update'.
  items.[N].metadata.managedFields.[N].time
    string    Time is a wrapper around time.Time which supports correct marshalingto YAML and JSON. Wrappers are provided for many of the factory methods thatthe time package offers.
  items.[N].metadata.name
    string    Name must be unique within a namespace. Is required when creating resources, although some resources may allow a client to request the generation of an appropriate name automatically. Name is primarily intended for creation idempotence and configuration definition. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/identifiers#names
  items.[N].metadata.namespace
    string    Namespace defines the space within which each name must be unique. An empty namespace is equivalent to the "default" namespace, but "default" is the canonical representation. Not all objects are required to be scoped to a namespace - the value of this field for those objects will be empty.
    
    Must be a DNS_LABEL. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/namespaces
  items.[N].metadata.ownerReferences.[N].apiVersion
    string    API version of the referent.
  items.[N].metadata.ownerReferences.[N].blockOwnerDeletion
    boolean    If true, AND if the owner has the "foregroundDeletion" finalizer,then the owner cannot be deleted from the key-value store until this referenceis removed. Defaults to false. To set this field, a user needs "delete"permission of the owner, otherwise 422 (Unprocessable Entity) will be returned.
  items.[N].metadata.ownerReferences.[N].controller
    boolean    If true, this reference points to the managing controller.
  items.[N].metadata.ownerReferences.[N].kind
    string    Kind of the referent. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  items.[N].metadata.ownerReferences.[N].name
    string    Name of the referent. More info: http://kubernetes.io/docs/user-guide/identifiers#names
  items.[N].metadata.ownerReferences.[N].uid
    string    UID of the referent. More info: http://kubernetes.io/docs/user-guide/identifiers#uids
  items.[N].metadata.resourceVersion
    string    An opaque value that represents the internal version of this object that can be used by clients to determine when objects have changed. May be used for optimistic concurrency, change detection, and the watch operation on a resource or set of resources. Clients must treat these values as opaque and passed unmodified back to the server. They may only be valid for a particular resource or set of resources.
    
    Populated by the system. Read-only. Value must be treated as opaque by clients and . More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#concurrency-control-and-consistency
  items.[N].metadata.selfLink
    string    SelfLink is a URL representing this object. Populated by the system. Read-only.
    
    DEPRECATED Kubernetes will stop propagating this field in 1.20 release and the field is planned to be removed in 1.21 release.
  items.[N].metadata.uid
    string    UID is the unique in time and space value for this object. It is typically generated by the server on successful creation of a resource and is not allowed to change on PUT operations.
    
    Populated by the system. Read-only. More info: http://kubernetes.io/docs/user-guide/identifiers#uids
  items.[N].spec.maxRetry
    integer    The limit for retrying submiting job, default is 3
  items.[N].spec.minAvailable
    integer    The minimal available pods to run for this Job
  items.[N].spec.plugins
    object    Enabled task plugins when creating job.
  items.[N].spec.policies.[N].action
    string    The action that will be taken to the PodGroup according to Event.One of "Restart", "None". Default to None.
  items.[N].spec.policies.[N].event
    string    The Event recorded by scheduler; the controller takes actionsaccording to this Event.
  items.[N].spec.policies.[N].timeout
    object    Timeout is the grace period for controller to take actions. Defaultto nil (take action immediately).
  items.[N].spec.queue
    string    The name of the queue on which job should been created
  items.[N].spec.schedulerName
    string    SchedulerName is the default value of `tasks.template.spec.schedulerName`.
  items.[N].spec.tasks.[N].name
    string    Name specifies the name of tasks
  items.[N].spec.tasks.[N].policies.[N].action
    string    The action that will be taken to the PodGroup according to Event.One of "Restart", "None". Default to None.
  items.[N].spec.tasks.[N].policies.[N].event
    string    The Event recorded by scheduler; the controller takes actionsaccording to this Event.
  items.[N].spec.tasks.[N].policies.[N].timeout
    object    Timeout is the grace period for controller to take actions. Defaultto nil (take action immediately).
  items.[N].spec.tasks.[N].replicas
    integer    Replicas specifies the replicas of this TaskSpec in Job
  items.[N].spec.tasks.[N].template
    object    Specifies the pod that will be created for this TaskSpec whenexecuting a Job
  items.[N].spec.volumes.[N].mountPath
    string    Path within the container at which the volume should be mounted.Must not contain ':'.
  items.[N].spec.volumes.[N].volumeClaim.apiVersion
    string    APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources
  items.[N].spec.volumes.[N].volumeClaim.kind
    string    Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  items.[N].spec.volumes.[N].volumeClaim.metadata.annotations.{*}
    string    Annotations is an unstructured key value map stored with a resource that may be set by external tools to store and retrieve arbitrary metadata. They are not queryable and should be preserved when modifying objects. More info: http://kubernetes.io/docs/user-guide/annotations
  items.[N].spec.volumes.[N].volumeClaim.metadata.clusterName
    string    The name of the cluster which the object belongs to. This isused to distinguish resources with same name and namespace in differentclusters. This field is not set anywhere right now and apiserver is goingto ignore it if set in create or update request.
  items.[N].spec.volumes.[N].volumeClaim.metadata.creationTimestamp
    string    Time is a wrapper around time.Time which supports correct marshalingto YAML and JSON. Wrappers are provided for many of the factory methods thatthe time package offers.
  items.[N].spec.volumes.[N].volumeClaim.metadata.deletionGracePeriodSeconds
    integer    Number of seconds allowed for this object to gracefully terminatebefore it will be removed from the system. Only set when deletionTimestampis also set. May only be shortened. Read-only.
  items.[N].spec.volumes.[N].volumeClaim.metadata.deletionTimestamp
    string    Time is a wrapper around time.Time which supports correct marshalingto YAML and JSON. Wrappers are provided for many of the factory methods thatthe time package offers.
  items.[N].spec.volumes.[N].volumeClaim.metadata.finalizers.[N]
    array<string>    Must be empty before the object is deleted from the registry.Each entry is an identifier for the responsible component that will removethe entry from the list. If the deletionTimestamp of the object is non-nil,entries in this list can only be removed. Finalizers may be processed andremoved in any order. Order is NOT enforced because it introduces significantrisk of stuck finalizers. finalizers is a shared field, any actor with permissioncan reorder it. If the finalizer list is processed in order, then this canlead to a situation in which the component responsible for the first finalizerin the list is waiting for a signal (field value, external system, or other)produced by a component responsible for a finalizer later in the list, resultingin a deadlock. Without enforced ordering finalizers are free to order amongstthemselves and are not vulnerable to ordering changes in the list.
  items.[N].spec.volumes.[N].volumeClaim.metadata.generateName
    string    GenerateName is an optional prefix, used by the server, to generate a unique name ONLY IF the Name field has not been provided. If this field is used, the name returned to the client will be different than the name passed. This value will also be combined with a unique suffix. The provided value has the same validation rules as the Name field, and may be truncated by the length of the suffix required to make the value unique on the server.
    
    If this field is specified and the generated name exists, the server will NOT return a 409 - instead, it will either return 201 Created or 500 with Reason ServerTimeout indicating a unique name could not be found in the time allotted, and the client should retry (optionally after the time indicated in the Retry-After header).
    
    Applied only if Name is not specified. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#idempotency
  items.[N].spec.volumes.[N].volumeClaim.metadata.generation
    integer    A sequence number representing a specific generation of the desiredstate. Populated by the system. Read-only.
  items.[N].spec.volumes.[N].volumeClaim.metadata.labels.{*}
    string    Map of string keys and values that can be used to organize and categorize (scope and select) objects. May match selectors of replication controllers and services. More info: http://kubernetes.io/docs/user-guide/labels
  items.[N].spec.volumes.[N].volumeClaim.metadata.managedFields.[N].apiVersion
    string    APIVersion defines the version of this resource that this fieldset applies to. The format is "group/version" just like the top-level APIVersionfield. It is necessary to track the version of a field set because it cannotbe automatically converted.
  items.[N].spec.volumes.[N].volumeClaim.metadata.managedFields.[N].fieldsType
    string    FieldsType is the discriminator for the different fields format and version. There is currently only one possible value: "FieldsV1"
  items.[N].spec.volumes.[N].volumeClaim.metadata.managedFields.[N].fieldsV1
    object    FieldsV1 stores a set of fields in a data structure like a Trie, in JSON format.
    
    Each key is either a '.' representing the field itself, and will always map to an empty set, or a string representing a sub-field or item. The string will follow one of these four formats: 'f:<name>', where <name> is the name of a field in a struct, or key in a map 'v:<value>', where <value> is the exact json formatted value of a list item 'i:<index>', where <index> is position of a item in a list 'k:<keys>', where <keys> is a map of  a list item's key fields to their unique values If a key maps to an empty Fields value, the field that key represents is part of the set.
    
    The exact format is defined in sigs.k8s.io/structured-merge-diff
  items.[N].spec.volumes.[N].volumeClaim.metadata.managedFields.[N].manager
    string    Manager is an identifier of the workflow managing these fields.
  items.[N].spec.volumes.[N].volumeClaim.metadata.managedFields.[N].operation
    string    Operation is the type of operation which lead to this ManagedFieldsEntrybeing created. The only valid values for this field are 'Apply' and 'Update'.
  items.[N].spec.volumes.[N].volumeClaim.metadata.managedFields.[N].time
    string    Time is a wrapper around time.Time which supports correct marshalingto YAML and JSON. Wrappers are provided for many of the factory methods thatthe time package offers.
  items.[N].spec.volumes.[N].volumeClaim.metadata.name
    string    Name must be unique within a namespace. Is required when creating resources, although some resources may allow a client to request the generation of an appropriate name automatically. Name is primarily intended for creation idempotence and configuration definition. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/identifiers#names
  items.[N].spec.volumes.[N].volumeClaim.metadata.namespace
    string    Namespace defines the space within which each name must be unique. An empty namespace is equivalent to the "default" namespace, but "default" is the canonical representation. Not all objects are required to be scoped to a namespace - the value of this field for those objects will be empty.
    
    Must be a DNS_LABEL. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/namespaces
  items.[N].spec.volumes.[N].volumeClaim.metadata.ownerReferences.[N].apiVersion
    string    API version of the referent.
  items.[N].spec.volumes.[N].volumeClaim.metadata.ownerReferences.[N].blockOwnerDeletion
    boolean    If true, AND if the owner has the "foregroundDeletion" finalizer,then the owner cannot be deleted from the key-value store until this referenceis removed. Defaults to false. To set this field, a user needs "delete"permission of the owner, otherwise 422 (Unprocessable Entity) will be returned.
  items.[N].spec.volumes.[N].volumeClaim.metadata.ownerReferences.[N].controller
    boolean    If true, this reference points to the managing controller.
  items.[N].spec.volumes.[N].volumeClaim.metadata.ownerReferences.[N].kind
    string    Kind of the referent. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  items.[N].spec.volumes.[N].volumeClaim.metadata.ownerReferences.[N].name
    string    Name of the referent. More info: http://kubernetes.io/docs/user-guide/identifiers#names
  items.[N].spec.volumes.[N].volumeClaim.metadata.ownerReferences.[N].uid
    string    UID of the referent. More info: http://kubernetes.io/docs/user-guide/identifiers#uids
  items.[N].spec.volumes.[N].volumeClaim.metadata.resourceVersion
    string    An opaque value that represents the internal version of this object that can be used by clients to determine when objects have changed. May be used for optimistic concurrency, change detection, and the watch operation on a resource or set of resources. Clients must treat these values as opaque and passed unmodified back to the server. They may only be valid for a particular resource or set of resources.
    
    Populated by the system. Read-only. Value must be treated as opaque by clients and . More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#concurrency-control-and-consistency
  items.[N].spec.volumes.[N].volumeClaim.metadata.selfLink
    string    SelfLink is a URL representing this object. Populated by the system. Read-only.
    
    DEPRECATED Kubernetes will stop propagating this field in 1.20 release and the field is planned to be removed in 1.21 release.
  items.[N].spec.volumes.[N].volumeClaim.metadata.uid
    string    UID is the unique in time and space value for this object. It is typically generated by the server on successful creation of a resource and is not allowed to change on PUT operations.
    
    Populated by the system. Read-only. More info: http://kubernetes.io/docs/user-guide/identifiers#uids
  items.[N].spec.volumes.[N].volumeClaim.spec.accessModes.[N]
    array<string>    AccessModes contains the desired access modes the volume should have. More info: https://kubernetes.io/docs/concepts/storage/persistent-volumes#access-modes-1
  items.[N].spec.volumes.[N].volumeClaim.spec.dataSource.apiGroup
    string    APIGroup is the group for the resource being referenced. If APIGroupis not specified, the specified Kind must be in the core API group. Forany other third-party types, APIGroup is required.
  items.[N].spec.volumes.[N].volumeClaim.spec.dataSource.kind
    string    Kind is the type of resource being referenced
  items.[N].spec.volumes.[N].volumeClaim.spec.dataSource.name
    string    Name is the name of resource being referenced
  items.[N].spec.volumes.[N].volumeClaim.spec.resources.limits.{*}
    string    Limits describes the maximum amount of compute resources allowed. More info: https://kubernetes.io/docs/concepts/configuration/manage-compute-resources-container/
  items.[N].spec.volumes.[N].volumeClaim.spec.resources.requests.{*}
    string    Requests describes the minimum amount of compute resources required. If Requests is omitted for a container, it defaults to Limits if that is explicitly specified, otherwise to an implementation-defined value. More info: https://kubernetes.io/docs/concepts/configuration/manage-compute-resources-container/
  items.[N].spec.volumes.[N].volumeClaim.spec.selector.matchExpressions.[N].key
    string    key is the label key that the selector applies to.
  items.[N].spec.volumes.[N].volumeClaim.spec.selector.matchExpressions.[N].operator
    string    operator represents a key's relationship to a set of values.Valid operators are In, NotIn, Exists and DoesNotExist.
  items.[N].spec.volumes.[N].volumeClaim.spec.selector.matchExpressions.[N].values.[N]
    array<string>    values is an array of string values. If the operator is In orNotIn, the values array must be non-empty. If the operator is Exists orDoesNotExist, the values array must be empty. This array is replaced duringa strategic merge patch.
  items.[N].spec.volumes.[N].volumeClaim.spec.selector.matchLabels.{*}
    string    matchLabels is a map of {key,value} pairs. A single {key,value}in the matchLabels map is equivalent to an element of matchExpressions,whose key field is "key", the operator is "In", and the values array containsonly "value". The requirements are ANDed.
  items.[N].spec.volumes.[N].volumeClaim.spec.storageClassName
    string    Name of the StorageClass required by the claim. More info: https://kubernetes.io/docs/concepts/storage/persistent-volumes#class-1
  items.[N].spec.volumes.[N].volumeClaim.spec.volumeMode
    string    volumeMode defines what type of volume is required by the claim.Value of Filesystem is implied when not included in claim spec.
  items.[N].spec.volumes.[N].volumeClaim.spec.volumeName
    string    VolumeName is the binding reference to the PersistentVolume backingthis claim.
  items.[N].spec.volumes.[N].volumeClaim.status.accessModes.[N]
    array<string>    AccessModes contains the actual access modes the volume backing the PVC has. More info: https://kubernetes.io/docs/concepts/storage/persistent-volumes#access-modes-1
  items.[N].spec.volumes.[N].volumeClaim.status.capacity.{*}
    string    Represents the actual resources of the underlying volume.
  items.[N].spec.volumes.[N].volumeClaim.status.conditions.[N].lastProbeTime
    string    Time is a wrapper around time.Time which supports correct marshalingto YAML and JSON. Wrappers are provided for many of the factory methods thatthe time package offers.
  items.[N].spec.volumes.[N].volumeClaim.status.conditions.[N].lastTransitionTime
    string    Time is a wrapper around time.Time which supports correct marshalingto YAML and JSON. Wrappers are provided for many of the factory methods thatthe time package offers.
  items.[N].spec.volumes.[N].volumeClaim.status.conditions.[N].message
    string    Human-readable message indicating details about last transition.
  items.[N].spec.volumes.[N].volumeClaim.status.conditions.[N].reason
    string    Unique, this should be a short, machine understandable stringthat gives the reason for condition's last transition. If it reports "ResizeStarted"that means the underlying persistent volume is being resized.
  items.[N].spec.volumes.[N].volumeClaim.status.conditions.[N].status
    string    status is the status of the condition.
  items.[N].spec.volumes.[N].volumeClaim.status.conditions.[N].type
    string    type is the type of the condition.
  items.[N].spec.volumes.[N].volumeClaim.status.phase
    string    Phase represents the current phase of PersistentVolumeClaim.
  items.[N].spec.volumes.[N].volumeClaimName
    string    The name of the volume claim.
  items.[N].status.ControlledResources.{*}
    string    All of the resources that are controlled by this job.
  items.[N].status.Succeeded
    integer    The number of pods which reached phase Succeeded.
  items.[N].status.failed
    integer    The number of pods which reached phase Failed.
  items.[N].status.minAvailable
    integer    The minimal available pods to run for this Job
  items.[N].status.pending
    integer    The number of pending pods.
  items.[N].status.retryCount
    integer    The number that volcano retried to submit the job.
  items.[N].status.running
    integer    The number of running pods.
  items.[N].status.state.message
    string    Human-readable message indicating details about last transition.
  items.[N].status.state.phase
    string    The phase of Job
  items.[N].status.state.reason
    string    Unique, one-word, CamelCase reason for the condition's last transition.
  items.[N].status.version
    integer    Job's current version
  kind
    string    Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  metadata.continue
    string    continue may be set if the user set a limit on the number ofitems returned, and indicates that the server has more data available. Thevalue is opaque and may be used to issue another request to the endpointthat served this list to retrieve the next set of available objects. Continuinga consistent list may not be possible if the server configuration has changedor more than a few minutes have passed. The resourceVersion field returnedwhen using this continue value will be identical to the value in the firstresponse, unless you have received this token from an error message.
  metadata.remainingItemCount
    integer    remainingItemCount is the number of subsequent items in the listwhich are not included in this list response. If the list request containedlabel or field selectors, then the number of remaining items is unknownand the field will be left unset and omitted during serialization. If thelist is complete (either because it is not chunking or because this is thelast chunk), then there are no more remaining items and this field willbe left unset and omitted during serialization. Servers older than v1.15do not set this field. The intended use of the remainingItemCount is *estimating*the size of a collection. Clients should not rely on the remainingItemCountto be set or to be exact.
  metadata.resourceVersion
    string    String that identifies the server's internal version of this object that can be used by clients to determine when objects have changed. Value must be treated as opaque by clients and passed unmodified back to the server. Populated by the system. Read-only. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#concurrency-control-and-consistency
  metadata.selfLink
    string    selfLink is a URL representing this object. Populated by the system. Read-only.
    
    DEPRECATED Kubernetes will stop propagating this field in 1.20 release and the field is planned to be removed in 1.21 release.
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
        "name": "openmpi-hello-2-com",
        "namespace": "cci-namespace-42263891",
        "resourceVersion": "7625538",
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
                    "image": "*.*.5.235:20202/swr/openmpi-hello:3.28",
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
                    "image": "*.*.*.*:20202/swr/openmpi-hello:3.28",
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
    "resourceVersion": "7678090",
    "selfLink": "/apis/batch.volcano.sh/v1alpha1/namespaces/cci-namespace-42263891/jobs"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
