# listBatchV1beta1CronJobForAllNamespaces

查询所有namespace下所有CronJob的详细信息。

- 云服务：CCI（CCI）
- 接口版本：v1
- 请求方式：`GET /apis/batch/v1beta1/cronjobs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --allowWatchBookmarks
    optional    boolean    query    allowWatchBookmarks requests watch events with type "BOOKMARK". Servers that do not implement bookmarks may ignore this flag and bookmarks are sent at the server's discretion. Clients should not assume bookmarks are returned at any specific interval, nor may they assume the server will send any BOOKMARK event during a session. If this is not a watch, this field is ignored. If the feature gate WatchBookmarks is not enabled in apiserver, this field is ignored.
  --continue
    optional    string    query    The continue option should be set when retrieving more results from the server. Since this value is server defined, clients may only use the continue value from a previous query result with identical query parameters (except for the value of continue) and the server may reject a continue value it does not recognize. If the specified continue value is no longer valid whether due to expiration (generally five to fifteen minutes) or a configuration change on the server, the server will respond with a 410 ResourceExpired error together with a continue token. If the client needs a consistent list, it must restart their list without the continue field. Otherwise, the client may send another list request with the token received with the 410 error, the server will respond with a list starting from the next key, but from the latest snapshot, which is inconsistent from the previous list results - objects that are created, modified, or deleted after the first list request will be included in the response, as long as their keys are after the "next key".
    
    This field is not supported when watch is true. Clients may start a watch from the last resourceVersion value returned by the server and not miss any modifications.
  --fieldSelector
    optional    string    query    A selector to restrict the list of returned objects by their fields. Defaults to everything.
  --labelSelector
    optional    string    query    A selector to restrict the list of returned objects by their labels. Defaults to everything.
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
    optional    integer    query    Timeout for the list/watch call. This limits the duration of the call, regardless of any activity or inactivity.
  --watch
    optional    boolean    query    Watch for changes to the described resources and return them as a stream of add, update, and remove notifications. Specify resourceVersion.
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CCI listBatchV1beta1CronJobForAllNamespaces/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCI listBatchV1beta1CronJobForAllNamespaces/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CCI listBatchV1beta1CronJobForAllNamespaces/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  apiVersion
    string    APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources
  items.[N].apiVersion
    string    APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources
  items.[N].kind
    string    Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  items.[N].metadata.annotations.{*}
    string    Annotations is an unstructured key value map stored with a resource that may be set by external tools to store and retrieve arbitrary metadata. They are not queryable and should be preserved when modifying objects. More info: http://kubernetes.io/docs/user-guide/annotations
  items.[N].metadata.clusterName
    string    The name of the cluster which the object belongs to. This is used to distinguish resources with same name and namespace in different clusters. This field is not set anywhere right now and apiserver is going to ignore it if set in create or update request.
  items.[N].metadata.creationTimestamp
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  items.[N].metadata.deletionGracePeriodSeconds
    integer    Number of seconds allowed for this object to gracefully terminate before it will be removed from the system. Only set when deletionTimestamp is also set. May only be shortened. Read-only.
  items.[N].metadata.deletionTimestamp
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  items.[N].metadata.finalizers.[N]
    array<string>    Must be empty before the object is deleted from the registry. Each entry is an identifier for the responsible component that will remove the entry from the list. If the deletionTimestamp of the object is non-nil, entries in this list can only be removed. Finalizers may be processed and removed in any order.  Order is NOT enforced because it introduces significant risk of stuck finalizers. finalizers is a shared field, any actor with permission can reorder it. If the finalizer list is processed in order, then this can lead to a situation in which the component responsible for the first finalizer in the list is waiting for a signal (field value, external system, or other) produced by a component responsible for a finalizer later in the list, resulting in a deadlock. Without enforced ordering finalizers are free to order amongst themselves and are not vulnerable to ordering changes in the list.
  items.[N].metadata.generateName
    string    GenerateName is an optional prefix, used by the server, to generate a unique name ONLY IF the Name field has not been provided. If this field is used, the name returned to the client will be different than the name passed. This value will also be combined with a unique suffix. The provided value has the same validation rules as the Name field, and may be truncated by the length of the suffix required to make the value unique on the server.
    
    If this field is specified and the generated name exists, the server will NOT return a 409 - instead, it will either return 201 Created or 500 with Reason ServerTimeout indicating a unique name could not be found in the time allotted, and the client should retry (optionally after the time indicated in the Retry-After header).
    
    Applied only if Name is not specified. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#idempotency
  items.[N].metadata.generation
    integer    A sequence number representing a specific generation of the desired state. Populated by the system. Read-only.
  items.[N].metadata.labels.{*}
    string    Map of string keys and values that can be used to organize and categorize (scope and select) objects. May match selectors of replication controllers and services. More info: http://kubernetes.io/docs/user-guide/labels
  items.[N].metadata.managedFields.[N].apiVersion
    string    APIVersion defines the version of this resource that this field set applies to. The format is "group/version" just like the top-level APIVersion field. It is necessary to track the version of a field set because it cannot be automatically converted.
  items.[N].metadata.managedFields.[N].fieldsType
    string    FieldsType is the discriminator for the different fields format and version. There is currently only one possible value: "FieldsV1"
  items.[N].metadata.managedFields.[N].fieldsV1
    object    FieldsV1 stores a set of fields in a data structure like a Trie, in JSON format.
    
    Each key is either a '.' representing the field itself, and will always map to an empty set, or a string representing a sub-field or item. The string will follow one of these four formats: 'f:<name>', where <name> is the name of a field in a struct, or key in a map 'v:<value>', where <value> is the exact json formatted value of a list item 'i:<index>', where <index> is position of a item in a list 'k:<keys>', where <keys> is a map of  a list item's key fields to their unique values If a key maps to an empty Fields value, the field that key represents is part of the set.
    
    The exact format is defined in sigs.k8s.io/structured-merge-diff
  items.[N].metadata.managedFields.[N].manager
    string    Manager is an identifier of the workflow managing these fields.
  items.[N].metadata.managedFields.[N].operation
    string    Operation is the type of operation which lead to this ManagedFieldsEntry being created. The only valid values for this field are 'Apply' and 'Update'.
  items.[N].metadata.managedFields.[N].time
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  items.[N].metadata.name
    string    Name must be unique within a namespace. Is required when creating resources, although some resources may allow a client to request the generation of an appropriate name automatically. Name is primarily intended for creation idempotence and configuration definition. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/identifiers#names
  items.[N].metadata.namespace
    string    Namespace defines the space within which each name must be unique. An empty namespace is equivalent to the "default" namespace, but "default" is the canonical representation. Not all objects are required to be scoped to a namespace - the value of this field for those objects will be empty.
    
    Must be a DNS_LABEL. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/namespaces
  items.[N].metadata.ownerReferences.[N].apiVersion
    string    API version of the referent.
  items.[N].metadata.ownerReferences.[N].blockOwnerDeletion
    boolean    If true, AND if the owner has the "foregroundDeletion" finalizer, then the owner cannot be deleted from the key-value store until this reference is removed. Defaults to false. To set this field, a user needs "delete" permission of the owner, otherwise 422 (Unprocessable Entity) will be returned.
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
  items.[N].spec.concurrencyPolicy
    string    Specifies how to treat concurrent executions of a Job. Valid values are: - "Allow" (default): allows CronJobs to run concurrently; - "Forbid": forbids concurrent runs, skipping next run if previous run hasn't finished yet; - "Replace": cancels currently running job and replaces it with a new one
  items.[N].spec.failedJobsHistoryLimit
    integer    The number of failed finished jobs to retain. This is a pointer to distinguish between explicit zero and not specified. Defaults to 1.
  items.[N].spec.jobTemplate.metadata.annotations.{*}
    string    Annotations is an unstructured key value map stored with a resource that may be set by external tools to store and retrieve arbitrary metadata. They are not queryable and should be preserved when modifying objects. More info: http://kubernetes.io/docs/user-guide/annotations
  items.[N].spec.jobTemplate.metadata.clusterName
    string    The name of the cluster which the object belongs to. This is used to distinguish resources with same name and namespace in different clusters. This field is not set anywhere right now and apiserver is going to ignore it if set in create or update request.
  items.[N].spec.jobTemplate.metadata.creationTimestamp
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  items.[N].spec.jobTemplate.metadata.deletionGracePeriodSeconds
    integer    Number of seconds allowed for this object to gracefully terminate before it will be removed from the system. Only set when deletionTimestamp is also set. May only be shortened. Read-only.
  items.[N].spec.jobTemplate.metadata.deletionTimestamp
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  items.[N].spec.jobTemplate.metadata.finalizers.[N]
    array<string>    Must be empty before the object is deleted from the registry. Each entry is an identifier for the responsible component that will remove the entry from the list. If the deletionTimestamp of the object is non-nil, entries in this list can only be removed. Finalizers may be processed and removed in any order.  Order is NOT enforced because it introduces significant risk of stuck finalizers. finalizers is a shared field, any actor with permission can reorder it. If the finalizer list is processed in order, then this can lead to a situation in which the component responsible for the first finalizer in the list is waiting for a signal (field value, external system, or other) produced by a component responsible for a finalizer later in the list, resulting in a deadlock. Without enforced ordering finalizers are free to order amongst themselves and are not vulnerable to ordering changes in the list.
  items.[N].spec.jobTemplate.metadata.generateName
    string    GenerateName is an optional prefix, used by the server, to generate a unique name ONLY IF the Name field has not been provided. If this field is used, the name returned to the client will be different than the name passed. This value will also be combined with a unique suffix. The provided value has the same validation rules as the Name field, and may be truncated by the length of the suffix required to make the value unique on the server.
    
    If this field is specified and the generated name exists, the server will NOT return a 409 - instead, it will either return 201 Created or 500 with Reason ServerTimeout indicating a unique name could not be found in the time allotted, and the client should retry (optionally after the time indicated in the Retry-After header).
    
    Applied only if Name is not specified. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#idempotency
  items.[N].spec.jobTemplate.metadata.generation
    integer    A sequence number representing a specific generation of the desired state. Populated by the system. Read-only.
  items.[N].spec.jobTemplate.metadata.labels.{*}
    string    Map of string keys and values that can be used to organize and categorize (scope and select) objects. May match selectors of replication controllers and services. More info: http://kubernetes.io/docs/user-guide/labels
  items.[N].spec.jobTemplate.metadata.managedFields.[N].apiVersion
    string    APIVersion defines the version of this resource that this field set applies to. The format is "group/version" just like the top-level APIVersion field. It is necessary to track the version of a field set because it cannot be automatically converted.
  items.[N].spec.jobTemplate.metadata.managedFields.[N].fieldsType
    string    FieldsType is the discriminator for the different fields format and version. There is currently only one possible value: "FieldsV1"
  items.[N].spec.jobTemplate.metadata.managedFields.[N].fieldsV1
    object    FieldsV1 stores a set of fields in a data structure like a Trie, in JSON format.
    
    Each key is either a '.' representing the field itself, and will always map to an empty set, or a string representing a sub-field or item. The string will follow one of these four formats: 'f:<name>', where <name> is the name of a field in a struct, or key in a map 'v:<value>', where <value> is the exact json formatted value of a list item 'i:<index>', where <index> is position of a item in a list 'k:<keys>', where <keys> is a map of  a list item's key fields to their unique values If a key maps to an empty Fields value, the field that key represents is part of the set.
    
    The exact format is defined in sigs.k8s.io/structured-merge-diff
  items.[N].spec.jobTemplate.metadata.managedFields.[N].manager
    string    Manager is an identifier of the workflow managing these fields.
  items.[N].spec.jobTemplate.metadata.managedFields.[N].operation
    string    Operation is the type of operation which lead to this ManagedFieldsEntry being created. The only valid values for this field are 'Apply' and 'Update'.
  items.[N].spec.jobTemplate.metadata.managedFields.[N].time
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  items.[N].spec.jobTemplate.metadata.name
    string    Name must be unique within a namespace. Is required when creating resources, although some resources may allow a client to request the generation of an appropriate name automatically. Name is primarily intended for creation idempotence and configuration definition. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/identifiers#names
  items.[N].spec.jobTemplate.metadata.namespace
    string    Namespace defines the space within which each name must be unique. An empty namespace is equivalent to the "default" namespace, but "default" is the canonical representation. Not all objects are required to be scoped to a namespace - the value of this field for those objects will be empty.
    
    Must be a DNS_LABEL. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/namespaces
  items.[N].spec.jobTemplate.metadata.ownerReferences.[N].apiVersion
    string    API version of the referent.
  items.[N].spec.jobTemplate.metadata.ownerReferences.[N].blockOwnerDeletion
    boolean    If true, AND if the owner has the "foregroundDeletion" finalizer, then the owner cannot be deleted from the key-value store until this reference is removed. Defaults to false. To set this field, a user needs "delete" permission of the owner, otherwise 422 (Unprocessable Entity) will be returned.
  items.[N].spec.jobTemplate.metadata.ownerReferences.[N].controller
    boolean    If true, this reference points to the managing controller.
  items.[N].spec.jobTemplate.metadata.ownerReferences.[N].kind
    string    Kind of the referent. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  items.[N].spec.jobTemplate.metadata.ownerReferences.[N].name
    string    Name of the referent. More info: http://kubernetes.io/docs/user-guide/identifiers#names
  items.[N].spec.jobTemplate.metadata.ownerReferences.[N].uid
    string    UID of the referent. More info: http://kubernetes.io/docs/user-guide/identifiers#uids
  items.[N].spec.jobTemplate.metadata.resourceVersion
    string    An opaque value that represents the internal version of this object that can be used by clients to determine when objects have changed. May be used for optimistic concurrency, change detection, and the watch operation on a resource or set of resources. Clients must treat these values as opaque and passed unmodified back to the server. They may only be valid for a particular resource or set of resources.
    
    Populated by the system. Read-only. Value must be treated as opaque by clients and . More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#concurrency-control-and-consistency
  items.[N].spec.jobTemplate.metadata.selfLink
    string    SelfLink is a URL representing this object. Populated by the system. Read-only.
    
    DEPRECATED Kubernetes will stop propagating this field in 1.20 release and the field is planned to be removed in 1.21 release.
  items.[N].spec.jobTemplate.metadata.uid
    string    UID is the unique in time and space value for this object. It is typically generated by the server on successful creation of a resource and is not allowed to change on PUT operations.
    
    Populated by the system. Read-only. More info: http://kubernetes.io/docs/user-guide/identifiers#uids
  items.[N].spec.jobTemplate.spec.activeDeadlineSeconds
    integer    Specifies the duration in seconds relative to the startTime that the job may be active before the system tries to terminate it; value must be positive integer
  items.[N].spec.jobTemplate.spec.backoffLimit
    integer    Specifies the number of retries before marking this job failed. Defaults to 6
  items.[N].spec.jobTemplate.spec.completions
    integer    Specifies the desired number of successfully finished pods the job should be run with.  Setting to nil means that the success of any pod signals the success of all pods, and allows parallelism to have any positive value.  Setting to 1 means that parallelism is limited to 1 and the success of that pod signals the success of the job. More info: https://kubernetes.io/docs/concepts/workloads/controllers/jobs-run-to-completion/
  items.[N].spec.jobTemplate.spec.manualSelector
    boolean    manualSelector controls generation of pod labels and pod selectors. Leave `manualSelector` unset unless you are certain what you are doing. When false or unset, the system pick labels unique to this job and appends those labels to the pod template.  When true, the user is responsible for picking unique labels and specifying the selector.  Failure to pick a unique label may cause this and other jobs to not function correctly.  However, You may see `manualSelector=true` in jobs that were created with the old `extensions/v1beta1` API. More info: https://kubernetes.io/docs/concepts/workloads/controllers/jobs-run-to-completion/#specifying-your-own-pod-selector
  items.[N].spec.jobTemplate.spec.parallelism
    integer    Specifies the maximum desired number of pods the job should run at any given time. The actual number of pods running in steady state will be less than this number when ((.spec.completions - .status.successful) < .spec.parallelism), i.e. when the work left to do is less than max parallelism. More info: https://kubernetes.io/docs/concepts/workloads/controllers/jobs-run-to-completion/
  items.[N].spec.jobTemplate.spec.selector.matchExpressions.[N].key
    string    key is the label key that the selector applies to.
  items.[N].spec.jobTemplate.spec.selector.matchExpressions.[N].operator
    string    operator represents a key's relationship to a set of values. Valid operators are In, NotIn, Exists and DoesNotExist.
  items.[N].spec.jobTemplate.spec.selector.matchExpressions.[N].values.[N]
    array<string>    values is an array of string values. If the operator is In or NotIn, the values array must be non-empty. If the operator is Exists or DoesNotExist, the values array must be empty. This array is replaced during a strategic merge patch.
  items.[N].spec.jobTemplate.spec.selector.matchLabels.{*}
    string    matchLabels is a map of {key,value} pairs. A single {key,value} in the matchLabels map is equivalent to an element of matchExpressions, whose key field is "key", the operator is "In", and the values array contains only "value". The requirements are ANDed.
  items.[N].spec.jobTemplate.spec.template.metadata.annotations.{*}
    string    Annotations is an unstructured key value map stored with a resource that may be set by external tools to store and retrieve arbitrary metadata. They are not queryable and should be preserved when modifying objects. More info: http://kubernetes.io/docs/user-guide/annotations
  items.[N].spec.jobTemplate.spec.template.metadata.clusterName
    string    The name of the cluster which the object belongs to. This is used to distinguish resources with same name and namespace in different clusters. This field is not set anywhere right now and apiserver is going to ignore it if set in create or update request.
  items.[N].spec.jobTemplate.spec.template.metadata.creationTimestamp
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  items.[N].spec.jobTemplate.spec.template.metadata.deletionGracePeriodSeconds
    integer    Number of seconds allowed for this object to gracefully terminate before it will be removed from the system. Only set when deletionTimestamp is also set. May only be shortened. Read-only.
  items.[N].spec.jobTemplate.spec.template.metadata.deletionTimestamp
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  items.[N].spec.jobTemplate.spec.template.metadata.finalizers.[N]
    array<string>    Must be empty before the object is deleted from the registry. Each entry is an identifier for the responsible component that will remove the entry from the list. If the deletionTimestamp of the object is non-nil, entries in this list can only be removed. Finalizers may be processed and removed in any order.  Order is NOT enforced because it introduces significant risk of stuck finalizers. finalizers is a shared field, any actor with permission can reorder it. If the finalizer list is processed in order, then this can lead to a situation in which the component responsible for the first finalizer in the list is waiting for a signal (field value, external system, or other) produced by a component responsible for a finalizer later in the list, resulting in a deadlock. Without enforced ordering finalizers are free to order amongst themselves and are not vulnerable to ordering changes in the list.
  items.[N].spec.jobTemplate.spec.template.metadata.generateName
    string    GenerateName is an optional prefix, used by the server, to generate a unique name ONLY IF the Name field has not been provided. If this field is used, the name returned to the client will be different than the name passed. This value will also be combined with a unique suffix. The provided value has the same validation rules as the Name field, and may be truncated by the length of the suffix required to make the value unique on the server.
    
    If this field is specified and the generated name exists, the server will NOT return a 409 - instead, it will either return 201 Created or 500 with Reason ServerTimeout indicating a unique name could not be found in the time allotted, and the client should retry (optionally after the time indicated in the Retry-After header).
    
    Applied only if Name is not specified. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#idempotency
  items.[N].spec.jobTemplate.spec.template.metadata.generation
    integer    A sequence number representing a specific generation of the desired state. Populated by the system. Read-only.
  items.[N].spec.jobTemplate.spec.template.metadata.labels.{*}
    string    Map of string keys and values that can be used to organize and categorize (scope and select) objects. May match selectors of replication controllers and services. More info: http://kubernetes.io/docs/user-guide/labels
  items.[N].spec.jobTemplate.spec.template.metadata.managedFields.[N].apiVersion
    string    APIVersion defines the version of this resource that this field set applies to. The format is "group/version" just like the top-level APIVersion field. It is necessary to track the version of a field set because it cannot be automatically converted.
  items.[N].spec.jobTemplate.spec.template.metadata.managedFields.[N].fieldsType
    string    FieldsType is the discriminator for the different fields format and version. There is currently only one possible value: "FieldsV1"
  items.[N].spec.jobTemplate.spec.template.metadata.managedFields.[N].fieldsV1
    object    FieldsV1 stores a set of fields in a data structure like a Trie, in JSON format.
    
    Each key is either a '.' representing the field itself, and will always map to an empty set, or a string representing a sub-field or item. The string will follow one of these four formats: 'f:<name>', where <name> is the name of a field in a struct, or key in a map 'v:<value>', where <value> is the exact json formatted value of a list item 'i:<index>', where <index> is position of a item in a list 'k:<keys>', where <keys> is a map of  a list item's key fields to their unique values If a key maps to an empty Fields value, the field that key represents is part of the set.
    
    The exact format is defined in sigs.k8s.io/structured-merge-diff
  items.[N].spec.jobTemplate.spec.template.metadata.managedFields.[N].manager
    string    Manager is an identifier of the workflow managing these fields.
  items.[N].spec.jobTemplate.spec.template.metadata.managedFields.[N].operation
    string    Operation is the type of operation which lead to this ManagedFieldsEntry being created. The only valid values for this field are 'Apply' and 'Update'.
  items.[N].spec.jobTemplate.spec.template.metadata.managedFields.[N].time
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  items.[N].spec.jobTemplate.spec.template.metadata.name
    string    Name must be unique within a namespace. Is required when creating resources, although some resources may allow a client to request the generation of an appropriate name automatically. Name is primarily intended for creation idempotence and configuration definition. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/identifiers#names
  items.[N].spec.jobTemplate.spec.template.metadata.namespace
    string    Namespace defines the space within which each name must be unique. An empty namespace is equivalent to the "default" namespace, but "default" is the canonical representation. Not all objects are required to be scoped to a namespace - the value of this field for those objects will be empty.
    
    Must be a DNS_LABEL. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/namespaces
  items.[N].spec.jobTemplate.spec.template.metadata.ownerReferences.[N].apiVersion
    string    API version of the referent.
  items.[N].spec.jobTemplate.spec.template.metadata.ownerReferences.[N].blockOwnerDeletion
    boolean    If true, AND if the owner has the "foregroundDeletion" finalizer, then the owner cannot be deleted from the key-value store until this reference is removed. Defaults to false. To set this field, a user needs "delete" permission of the owner, otherwise 422 (Unprocessable Entity) will be returned.
  items.[N].spec.jobTemplate.spec.template.metadata.ownerReferences.[N].controller
    boolean    If true, this reference points to the managing controller.
  items.[N].spec.jobTemplate.spec.template.metadata.ownerReferences.[N].kind
    string    Kind of the referent. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  items.[N].spec.jobTemplate.spec.template.metadata.ownerReferences.[N].name
    string    Name of the referent. More info: http://kubernetes.io/docs/user-guide/identifiers#names
  items.[N].spec.jobTemplate.spec.template.metadata.ownerReferences.[N].uid
    string    UID of the referent. More info: http://kubernetes.io/docs/user-guide/identifiers#uids
  items.[N].spec.jobTemplate.spec.template.metadata.resourceVersion
    string    An opaque value that represents the internal version of this object that can be used by clients to determine when objects have changed. May be used for optimistic concurrency, change detection, and the watch operation on a resource or set of resources. Clients must treat these values as opaque and passed unmodified back to the server. They may only be valid for a particular resource or set of resources.
    
    Populated by the system. Read-only. Value must be treated as opaque by clients and . More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#concurrency-control-and-consistency
  items.[N].spec.jobTemplate.spec.template.metadata.selfLink
    string    SelfLink is a URL representing this object. Populated by the system. Read-only.
    
    DEPRECATED Kubernetes will stop propagating this field in 1.20 release and the field is planned to be removed in 1.21 release.
  items.[N].spec.jobTemplate.spec.template.metadata.uid
    string    UID is the unique in time and space value for this object. It is typically generated by the server on successful creation of a resource and is not allowed to change on PUT operations.
    
    Populated by the system. Read-only. More info: http://kubernetes.io/docs/user-guide/identifiers#uids
  items.[N].spec.jobTemplate.spec.template.spec.activeDeadlineSeconds
    integer    Optional duration in seconds the pod may be active on the node relative to StartTime before the system will actively try to mark it failed and kill associated containers. Value must be a positive integer.
  items.[N].spec.jobTemplate.spec.template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].preference.matchExpressions.[N].key
    string    The label key that the selector applies to.
  items.[N].spec.jobTemplate.spec.template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].preference.matchExpressions.[N].operator
    string    Represents a key's relationship to a set of values. Valid operators are In, NotIn, Exists, DoesNotExist. Gt, and Lt.
  items.[N].spec.jobTemplate.spec.template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].preference.matchExpressions.[N].values.[N]
    array<string>    An array of string values. If the operator is In or NotIn, the values array must be non-empty. If the operator is Exists or DoesNotExist, the values array must be empty. If the operator is Gt or Lt, the values array must have a single element, which will be interpreted as an integer. This array is replaced during a strategic merge patch.
  items.[N].spec.jobTemplate.spec.template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].preference.matchFields.[N].key
    string    The label key that the selector applies to.
  items.[N].spec.jobTemplate.spec.template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].preference.matchFields.[N].operator
    string    Represents a key's relationship to a set of values. Valid operators are In, NotIn, Exists, DoesNotExist. Gt, and Lt.
  items.[N].spec.jobTemplate.spec.template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].preference.matchFields.[N].values.[N]
    array<string>    An array of string values. If the operator is In or NotIn, the values array must be non-empty. If the operator is Exists or DoesNotExist, the values array must be empty. If the operator is Gt or Lt, the values array must have a single element, which will be interpreted as an integer. This array is replaced during a strategic merge patch.
  items.[N].spec.jobTemplate.spec.template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].weight
    integer    Weight associated with matching the corresponding nodeSelectorTerm, in the range 1-100.
  items.[N].spec.jobTemplate.spec.template.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.[N].matchExpressions.[N].key
    string    The label key that the selector applies to.
  items.[N].spec.jobTemplate.spec.template.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.[N].matchExpressions.[N].operator
    string    Represents a key's relationship to a set of values. Valid operators are In, NotIn, Exists, DoesNotExist. Gt, and Lt.
  items.[N].spec.jobTemplate.spec.template.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.[N].matchExpressions.[N].values.[N]
    array<string>    An array of string values. If the operator is In or NotIn, the values array must be non-empty. If the operator is Exists or DoesNotExist, the values array must be empty. If the operator is Gt or Lt, the values array must have a single element, which will be interpreted as an integer. This array is replaced during a strategic merge patch.
  items.[N].spec.jobTemplate.spec.template.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.[N].matchFields.[N].key
    string    The label key that the selector applies to.
  items.[N].spec.jobTemplate.spec.template.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.[N].matchFields.[N].operator
    string    Represents a key's relationship to a set of values. Valid operators are In, NotIn, Exists, DoesNotExist. Gt, and Lt.
  items.[N].spec.jobTemplate.spec.template.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.[N].matchFields.[N].values.[N]
    array<string>    An array of string values. If the operator is In or NotIn, the values array must be non-empty. If the operator is Exists or DoesNotExist, the values array must be empty. If the operator is Gt or Lt, the values array must have a single element, which will be interpreted as an integer. This array is replaced during a strategic merge patch.
  items.[N].spec.jobTemplate.spec.template.spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchExpressions.[N].key
    string    key is the label key that the selector applies to.
  items.[N].spec.jobTemplate.spec.template.spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchExpressions.[N].operator
    string    operator represents a key's relationship to a set of values. Valid operators are In, NotIn, Exists and DoesNotExist.
  items.[N].spec.jobTemplate.spec.template.spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchExpressions.[N].values.[N]
    array<string>    values is an array of string values. If the operator is In or NotIn, the values array must be non-empty. If the operator is Exists or DoesNotExist, the values array must be empty. This array is replaced during a strategic merge patch.
  items.[N].spec.jobTemplate.spec.template.spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchLabels.{*}
    string    matchLabels is a map of {key,value} pairs. A single {key,value} in the matchLabels map is equivalent to an element of matchExpressions, whose key field is "key", the operator is "In", and the values array contains only "value". The requirements are ANDed.
  items.[N].spec.jobTemplate.spec.template.spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.namespaces.[N]
    array<string>    namespaces specifies which namespaces the labelSelector applies to (matches against); null or empty list means "this pod's namespace"
  items.[N].spec.jobTemplate.spec.template.spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.topologyKey
    string    This pod should be co-located (affinity) or not co-located (anti-affinity) with the pods matching the labelSelector in the specified namespaces, where co-located is defined as running on a node whose value of the label with key topologyKey matches that of any node on which any of the selected pods is running. Empty topologyKey is not allowed.
  items.[N].spec.jobTemplate.spec.template.spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].weight
    integer    weight associated with matching the corresponding podAffinityTerm, in the range 1-100.
  items.[N].spec.jobTemplate.spec.template.spec.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchExpressions.[N].key
    string    key is the label key that the selector applies to.
  items.[N].spec.jobTemplate.spec.template.spec.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchExpressions.[N].operator
    string    operator represents a key's relationship to a set of values. Valid operators are In, NotIn, Exists and DoesNotExist.
  items.[N].spec.jobTemplate.spec.template.spec.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchExpressions.[N].values.[N]
    array<string>    values is an array of string values. If the operator is In or NotIn, the values array must be non-empty. If the operator is Exists or DoesNotExist, the values array must be empty. This array is replaced during a strategic merge patch.
  items.[N].spec.jobTemplate.spec.template.spec.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchLabels.{*}
    string    matchLabels is a map of {key,value} pairs. A single {key,value} in the matchLabels map is equivalent to an element of matchExpressions, whose key field is "key", the operator is "In", and the values array contains only "value". The requirements are ANDed.
  items.[N].spec.jobTemplate.spec.template.spec.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].namespaces.[N]
    array<string>    namespaces specifies which namespaces the labelSelector applies to (matches against); null or empty list means "this pod's namespace"
  items.[N].spec.jobTemplate.spec.template.spec.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].topologyKey
    string    This pod should be co-located (affinity) or not co-located (anti-affinity) with the pods matching the labelSelector in the specified namespaces, where co-located is defined as running on a node whose value of the label with key topologyKey matches that of any node on which any of the selected pods is running. Empty topologyKey is not allowed.
  items.[N].spec.jobTemplate.spec.template.spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchExpressions.[N].key
    string    key is the label key that the selector applies to.
  items.[N].spec.jobTemplate.spec.template.spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchExpressions.[N].operator
    string    operator represents a key's relationship to a set of values. Valid operators are In, NotIn, Exists and DoesNotExist.
  items.[N].spec.jobTemplate.spec.template.spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchExpressions.[N].values.[N]
    array<string>    values is an array of string values. If the operator is In or NotIn, the values array must be non-empty. If the operator is Exists or DoesNotExist, the values array must be empty. This array is replaced during a strategic merge patch.
  items.[N].spec.jobTemplate.spec.template.spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchLabels.{*}
    string    matchLabels is a map of {key,value} pairs. A single {key,value} in the matchLabels map is equivalent to an element of matchExpressions, whose key field is "key", the operator is "In", and the values array contains only "value". The requirements are ANDed.
  items.[N].spec.jobTemplate.spec.template.spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.namespaces.[N]
    array<string>    namespaces specifies which namespaces the labelSelector applies to (matches against); null or empty list means "this pod's namespace"
  items.[N].spec.jobTemplate.spec.template.spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.topologyKey
    string    This pod should be co-located (affinity) or not co-located (anti-affinity) with the pods matching the labelSelector in the specified namespaces, where co-located is defined as running on a node whose value of the label with key topologyKey matches that of any node on which any of the selected pods is running. Empty topologyKey is not allowed.
  items.[N].spec.jobTemplate.spec.template.spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].weight
    integer    weight associated with matching the corresponding podAffinityTerm, in the range 1-100.
  items.[N].spec.jobTemplate.spec.template.spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchExpressions.[N].key
    string    key is the label key that the selector applies to.
  items.[N].spec.jobTemplate.spec.template.spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchExpressions.[N].operator
    string    operator represents a key's relationship to a set of values. Valid operators are In, NotIn, Exists and DoesNotExist.
  items.[N].spec.jobTemplate.spec.template.spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchExpressions.[N].values.[N]
    array<string>    values is an array of string values. If the operator is In or NotIn, the values array must be non-empty. If the operator is Exists or DoesNotExist, the values array must be empty. This array is replaced during a strategic merge patch.
  items.[N].spec.jobTemplate.spec.template.spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchLabels.{*}
    string    matchLabels is a map of {key,value} pairs. A single {key,value} in the matchLabels map is equivalent to an element of matchExpressions, whose key field is "key", the operator is "In", and the values array contains only "value". The requirements are ANDed.
  items.[N].spec.jobTemplate.spec.template.spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].namespaces.[N]
    array<string>    namespaces specifies which namespaces the labelSelector applies to (matches against); null or empty list means "this pod's namespace"
  items.[N].spec.jobTemplate.spec.template.spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].topologyKey
    string    This pod should be co-located (affinity) or not co-located (anti-affinity) with the pods matching the labelSelector in the specified namespaces, where co-located is defined as running on a node whose value of the label with key topologyKey matches that of any node on which any of the selected pods is running. Empty topologyKey is not allowed.
  items.[N].spec.jobTemplate.spec.template.spec.automountServiceAccountToken
    boolean    AutomountServiceAccountToken indicates whether a service account token should be automatically mounted.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].args.[N]
    array<string>    Arguments to the entrypoint. The docker image's CMD is used if this is not provided. Variable references $(VAR_NAME) are expanded using the container's environment. If a variable cannot be resolved, the reference in the input string will be unchanged. The $(VAR_NAME) syntax can be escaped with a double $$, ie: $$(VAR_NAME). Escaped references will never be expanded, regardless of whether the variable exists or not. Cannot be updated. More info: https://kubernetes.io/docs/tasks/inject-data-application/define-command-argument-container/#running-a-command-in-a-shell
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].command.[N]
    array<string>    Entrypoint array. Not executed within a shell. The docker image's ENTRYPOINT is used if this is not provided. Variable references $(VAR_NAME) are expanded using the container's environment. If a variable cannot be resolved, the reference in the input string will be unchanged. The $(VAR_NAME) syntax can be escaped with a double $$, ie: $$(VAR_NAME). Escaped references will never be expanded, regardless of whether the variable exists or not. Cannot be updated. More info: https://kubernetes.io/docs/tasks/inject-data-application/define-command-argument-container/#running-a-command-in-a-shell
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].env.[N].name
    string    Name of the environment variable. Must be a C_IDENTIFIER.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].env.[N].value
    string    Variable references $(VAR_NAME) are expanded using the previous defined environment variables in the container and any service environment variables. If a variable cannot be resolved, the reference in the input string will be unchanged. The $(VAR_NAME) syntax can be escaped with a double $$, ie: $$(VAR_NAME). Escaped references will never be expanded, regardless of whether the variable exists or not. Defaults to "".
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].env.[N].valueFrom.configMapKeyRef.key
    string    The key to select.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].env.[N].valueFrom.configMapKeyRef.name
    string    Name of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].env.[N].valueFrom.configMapKeyRef.optional
    boolean    Specify whether the ConfigMap or its key must be defined
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].env.[N].valueFrom.fieldRef.apiVersion
    string    Version of the schema the FieldPath is written in terms of, defaults to "v1".
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].env.[N].valueFrom.fieldRef.fieldPath
    string    Path of the field to select in the specified API version.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].env.[N].valueFrom.resourceFieldRef.containerName
    string    Container name: required for volumes, optional for env vars
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].env.[N].valueFrom.resourceFieldRef.divisor
    string    Quantity is a fixed-point representation of a number. It provides convenient marshaling/unmarshaling in JSON and YAML, in addition to String() and AsInt64() accessors.
    
    The serialization format is:
    
    <quantity>        ::= <signedNumber><suffix>
      (Note that <suffix> may be empty, from the "" case in <decimalSI>.)
    <digit>           ::= 0 | 1 | ... | 9 <digits>          ::= <digit> | <digit><digits> <number>          ::= <digits> | <digits>.<digits> | <digits>. | .<digits> <sign>            ::= "+" | "-" <signedNumber>    ::= <number> | <sign><number> <suffix>          ::= <binarySI> | <decimalExponent> | <decimalSI> <binarySI>        ::= Ki | Mi | Gi | Ti | Pi | Ei
      (International System of units; See: http://physics.nist.gov/cuu/Units/binary.html)
    <decimalSI>       ::= m | "" | k | M | G | T | P | E
      (Note that 1024 = 1Ki but 1000 = 1k; I didn't choose the capitalization.)
    <decimalExponent> ::= "e" <signedNumber> | "E" <signedNumber>
    
    No matter which of the three exponent forms is used, no quantity may represent a number greater than 2^63-1 in magnitude, nor may it have more than 3 decimal places. Numbers larger or more precise will be capped or rounded up. (E.g.: 0.1m will rounded up to 1m.) This may be extended in the future if we require larger or smaller quantities.
    
    When a Quantity is parsed from a string, it will remember the type of suffix it had, and will use the same type again when it is serialized.
    
    Before serializing, Quantity will be put in "canonical form". This means that Exponent/suffix will be adjusted up or down (with a corresponding increase or decrease in Mantissa) such that:
      a. No precision is lost
      b. No fractional digits will be emitted
      c. The exponent (or suffix) is as large as possible.
    The sign will be omitted unless the number is negative.
    
    Examples:
      1.5 will be serialized as "1500m"
      1.5Gi will be serialized as "1536Mi"
    
    Note that the quantity will NEVER be internally represented by a floating point number. That is the whole point of this exercise.
    
    Non-canonical values will still parse as long as they are well formed, but will be re-emitted in their canonical form. (So always use canonical form, or don't diff.)
    
    This format is intended to make it difficult to use these numbers without writing some sort of special handling code in the hopes that that will cause implementors to also use a fixed point implementation.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].env.[N].valueFrom.resourceFieldRef.resource
    string    Required: resource to select
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].env.[N].valueFrom.secretKeyRef.key
    string    The key of the secret to select from.  Must be a valid secret key.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].env.[N].valueFrom.secretKeyRef.name
    string    Name of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].env.[N].valueFrom.secretKeyRef.optional
    boolean    Specify whether the Secret or its key must be defined
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].envFrom.[N].configMapRef.name
    string    Name of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].envFrom.[N].configMapRef.optional
    boolean    Specify whether the ConfigMap must be defined
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].envFrom.[N].prefix
    string    An optional identifier to prepend to each key in the ConfigMap. Must be a C_IDENTIFIER.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].envFrom.[N].secretRef.name
    string    Name of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].envFrom.[N].secretRef.optional
    boolean    Specify whether the Secret must be defined
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].image
    string    Docker image name. More info: https://kubernetes.io/docs/concepts/containers/images This field is optional to allow higher level config management to default or override container images in workload controllers like Deployments and StatefulSets.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].imagePullPolicy
    string    Image pull policy. One of Always, Never, IfNotPresent. Defaults to Always if :latest tag is specified, or IfNotPresent otherwise. Cannot be updated. More info: https://kubernetes.io/docs/concepts/containers/images#updating-images
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].lifecycle.postStart.exec.command.[N]
    array<string>    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].lifecycle.postStart.httpGet.host
    string    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].lifecycle.postStart.httpGet.httpHeaders.[N].name
    string    The header field name
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].lifecycle.postStart.httpGet.httpHeaders.[N].value
    string    The header field value
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].lifecycle.postStart.httpGet.path
    string    Path to access on the HTTP server.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].lifecycle.postStart.httpGet.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].lifecycle.postStart.httpGet.scheme
    string    Scheme to use for connecting to the host. Defaults to HTTP.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].lifecycle.postStart.tcpSocket.host
    string    Optional: Host name to connect to, defaults to the pod IP.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].lifecycle.postStart.tcpSocket.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].lifecycle.preStop.exec.command.[N]
    array<string>    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].lifecycle.preStop.httpGet.host
    string    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].lifecycle.preStop.httpGet.httpHeaders.[N].name
    string    The header field name
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].lifecycle.preStop.httpGet.httpHeaders.[N].value
    string    The header field value
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].lifecycle.preStop.httpGet.path
    string    Path to access on the HTTP server.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].lifecycle.preStop.httpGet.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].lifecycle.preStop.httpGet.scheme
    string    Scheme to use for connecting to the host. Defaults to HTTP.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].lifecycle.preStop.tcpSocket.host
    string    Optional: Host name to connect to, defaults to the pod IP.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].lifecycle.preStop.tcpSocket.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].livenessProbe.exec.command.[N]
    array<string>    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].livenessProbe.failureThreshold
    integer    Minimum consecutive failures for the probe to be considered failed after having succeeded. Defaults to 3. Minimum value is 1.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].livenessProbe.httpGet.host
    string    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].livenessProbe.httpGet.httpHeaders.[N].name
    string    The header field name
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].livenessProbe.httpGet.httpHeaders.[N].value
    string    The header field value
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].livenessProbe.httpGet.path
    string    Path to access on the HTTP server.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].livenessProbe.httpGet.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].livenessProbe.httpGet.scheme
    string    Scheme to use for connecting to the host. Defaults to HTTP.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].livenessProbe.initialDelaySeconds
    integer    Number of seconds after the container has started before liveness probes are initiated. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].livenessProbe.periodSeconds
    integer    How often (in seconds) to perform the probe. Default to 10 seconds. Minimum value is 1.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].livenessProbe.successThreshold
    integer    Minimum consecutive successes for the probe to be considered successful after having failed. Defaults to 1. Must be 1 for liveness and startup. Minimum value is 1.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].livenessProbe.tcpSocket.host
    string    Optional: Host name to connect to, defaults to the pod IP.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].livenessProbe.tcpSocket.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].livenessProbe.timeoutSeconds
    integer    Number of seconds after which the probe times out. Defaults to 1 second. Minimum value is 1. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].name
    string    Name of the container specified as a DNS_LABEL. Each container in a pod must have a unique name (DNS_LABEL). Cannot be updated.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].ports.[N].containerPort
    integer    Number of port to expose on the pod's IP address. This must be a valid port number, 0 < x < 65536.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].ports.[N].hostIP
    string    What host IP to bind the external port to.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].ports.[N].hostPort
    integer    Number of port to expose on the host. If specified, this must be a valid port number, 0 < x < 65536. If HostNetwork is specified, this must match ContainerPort. Most containers do not need this.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].ports.[N].name
    string    If specified, this must be an IANA_SVC_NAME and unique within the pod. Each named port in a pod must have a unique name. Name for the port that can be referred to by services.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].ports.[N].protocol
    string    Protocol for port. Must be UDP, TCP, or SCTP. Defaults to "TCP".
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].readinessProbe.exec.command.[N]
    array<string>    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].readinessProbe.failureThreshold
    integer    Minimum consecutive failures for the probe to be considered failed after having succeeded. Defaults to 3. Minimum value is 1.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].readinessProbe.httpGet.host
    string    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].readinessProbe.httpGet.httpHeaders.[N].name
    string    The header field name
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].readinessProbe.httpGet.httpHeaders.[N].value
    string    The header field value
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].readinessProbe.httpGet.path
    string    Path to access on the HTTP server.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].readinessProbe.httpGet.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].readinessProbe.httpGet.scheme
    string    Scheme to use for connecting to the host. Defaults to HTTP.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].readinessProbe.initialDelaySeconds
    integer    Number of seconds after the container has started before liveness probes are initiated. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].readinessProbe.periodSeconds
    integer    How often (in seconds) to perform the probe. Default to 10 seconds. Minimum value is 1.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].readinessProbe.successThreshold
    integer    Minimum consecutive successes for the probe to be considered successful after having failed. Defaults to 1. Must be 1 for liveness and startup. Minimum value is 1.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].readinessProbe.tcpSocket.host
    string    Optional: Host name to connect to, defaults to the pod IP.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].readinessProbe.tcpSocket.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].readinessProbe.timeoutSeconds
    integer    Number of seconds after which the probe times out. Defaults to 1 second. Minimum value is 1. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].resources.limits.{*}
    string    Limits describes the maximum amount of compute resources allowed. More info: https://kubernetes.io/docs/concepts/configuration/manage-compute-resources-container/
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].resources.requests.{*}
    string    Requests describes the minimum amount of compute resources required. If Requests is omitted for a container, it defaults to Limits if that is explicitly specified, otherwise to an implementation-defined value. More info: https://kubernetes.io/docs/concepts/configuration/manage-compute-resources-container/
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].securityContext.allowPrivilegeEscalation
    boolean    AllowPrivilegeEscalation controls whether a process can gain more privileges than its parent process. This bool directly controls if the no_new_privs flag will be set on the container process. AllowPrivilegeEscalation is true always when the container is: 1) run as Privileged 2) has CAP_SYS_ADMIN
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].securityContext.capabilities.add.[N]
    array<string>    Added capabilities
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].securityContext.capabilities.drop.[N]
    array<string>    Removed capabilities
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].securityContext.privileged
    boolean    Run container in privileged mode. Processes in privileged containers are essentially equivalent to root on the host. Defaults to false.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].securityContext.procMount
    string    procMount denotes the type of proc mount to use for the containers. The default is DefaultProcMount which uses the container runtime defaults for readonly paths and masked paths. This requires the ProcMountType feature flag to be enabled.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].securityContext.readOnlyRootFilesystem
    boolean    Whether this container has a read-only root filesystem. Default is false.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].securityContext.runAsGroup
    integer    The GID to run the entrypoint of the container process. Uses runtime default if unset. May also be set in PodSecurityContext.  If set in both SecurityContext and PodSecurityContext, the value specified in SecurityContext takes precedence.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].securityContext.runAsNonRoot
    boolean    Indicates that the container must run as a non-root user. If true, the Kubelet will validate the image at runtime to ensure that it does not run as UID 0 (root) and fail to start the container if it does. If unset or false, no such validation will be performed. May also be set in PodSecurityContext.  If set in both SecurityContext and PodSecurityContext, the value specified in SecurityContext takes precedence.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].securityContext.runAsUser
    integer    The UID to run the entrypoint of the container process. Defaults to user specified in image metadata if unspecified. May also be set in PodSecurityContext.  If set in both SecurityContext and PodSecurityContext, the value specified in SecurityContext takes precedence.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].securityContext.seLinuxOptions.level
    string    Level is SELinux level label that applies to the container.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].securityContext.seLinuxOptions.role
    string    Role is a SELinux role label that applies to the container.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].securityContext.seLinuxOptions.type
    string    Type is a SELinux type label that applies to the container.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].securityContext.seLinuxOptions.user
    string    User is a SELinux user label that applies to the container.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].securityContext.seccompProfile.localhostProfile
    string    localhostProfile indicates a profile defined in a file on the node should be used. The profile must be preconfigured on the node to work. Must be a descending path, relative to the kubelet's configured seccomp profile location. Must only be set if type is "Localhost".
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].securityContext.seccompProfile.type
    string    type indicates which kind of seccomp profile will be applied. Valid options are:
    
    Localhost - a profile defined in a file on the node should be used. RuntimeDefault - the container runtime default profile should be used. Unconfined - no profile should be applied.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].securityContext.windowsOptions.gmsaCredentialSpec
    string    GMSACredentialSpec is where the GMSA admission webhook (https://github.com/kubernetes-sigs/windows-gmsa) inlines the contents of the GMSA credential spec named by the GMSACredentialSpecName field.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].securityContext.windowsOptions.gmsaCredentialSpecName
    string    GMSACredentialSpecName is the name of the GMSA credential spec to use.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].securityContext.windowsOptions.runAsUserName
    string    The UserName in Windows to run the entrypoint of the container process. Defaults to the user specified in image metadata if unspecified. May also be set in PodSecurityContext. If set in both SecurityContext and PodSecurityContext, the value specified in SecurityContext takes precedence.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].startupProbe.exec.command.[N]
    array<string>    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].startupProbe.failureThreshold
    integer    Minimum consecutive failures for the probe to be considered failed after having succeeded. Defaults to 3. Minimum value is 1.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].startupProbe.httpGet.host
    string    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].startupProbe.httpGet.httpHeaders.[N].name
    string    The header field name
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].startupProbe.httpGet.httpHeaders.[N].value
    string    The header field value
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].startupProbe.httpGet.path
    string    Path to access on the HTTP server.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].startupProbe.httpGet.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].startupProbe.httpGet.scheme
    string    Scheme to use for connecting to the host. Defaults to HTTP.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].startupProbe.initialDelaySeconds
    integer    Number of seconds after the container has started before liveness probes are initiated. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].startupProbe.periodSeconds
    integer    How often (in seconds) to perform the probe. Default to 10 seconds. Minimum value is 1.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].startupProbe.successThreshold
    integer    Minimum consecutive successes for the probe to be considered successful after having failed. Defaults to 1. Must be 1 for liveness and startup. Minimum value is 1.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].startupProbe.tcpSocket.host
    string    Optional: Host name to connect to, defaults to the pod IP.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].startupProbe.tcpSocket.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].startupProbe.timeoutSeconds
    integer    Number of seconds after which the probe times out. Defaults to 1 second. Minimum value is 1. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].stdin
    boolean    Whether this container should allocate a buffer for stdin in the container runtime. If this is not set, reads from stdin in the container will always result in EOF. Default is false.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].stdinOnce
    boolean    Whether the container runtime should close the stdin channel after it has been opened by a single attach. When stdin is true the stdin stream will remain open across multiple attach sessions. If stdinOnce is set to true, stdin is opened on container start, is empty until the first client attaches to stdin, and then remains open and accepts data until the client disconnects, at which time stdin is closed and remains closed until the container is restarted. If this flag is false, a container processes that reads from stdin will never receive an EOF. Default is false
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].terminationMessagePath
    string    Optional: Path at which the file to which the container's termination message will be written is mounted into the container's filesystem. Message written is intended to be brief final status, such as an assertion failure message. Will be truncated by the node if greater than 4096 bytes. The total message length across all containers will be limited to 12kb. Defaults to /dev/termination-log. Cannot be updated.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].terminationMessagePolicy
    string    Indicate how the termination message should be populated. File will use the contents of terminationMessagePath to populate the container status message on both success and failure. FallbackToLogsOnError will use the last chunk of container log output if the termination message file is empty and the container exited with an error. The log output is limited to 2048 bytes or 80 lines, whichever is smaller. Defaults to File. Cannot be updated.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].tty
    boolean    Whether this container should allocate a TTY for itself, also requires 'stdin' to be true. Default is false.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].volumeDevices.[N].devicePath
    string    devicePath is the path inside of the container that the device will be mapped to.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].volumeDevices.[N].name
    string    name must match the name of a persistentVolumeClaim in the pod
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].volumeMounts.[N].extendPathMode
    string    Extend the volume path by appending the pod metadata to the path according to specified  pattern. which provide a way of directory isolation and  help prevent the writing conflict between different pods.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].volumeMounts.[N].mountPath
    string    Path within the container at which the volume should be mounted.  Must not contain ':'.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].volumeMounts.[N].mountPropagation
    string    mountPropagation determines how mounts are propagated from the host to container and the other way around. When not set, MountPropagationNone is used. This field is beta in 1.10.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].volumeMounts.[N].name
    string    This must match the Name of a Volume.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].volumeMounts.[N].policy.logs.annotations.{*}
    string    Annotations for log.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].volumeMounts.[N].policy.logs.rotate
    string    Rotate strategy, including 'Daily' 'Hourly' 'Weekly'.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].volumeMounts.[N].readOnly
    boolean    Mounted read-only if true, read-write otherwise (false or unspecified). Defaults to false.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].volumeMounts.[N].subPath
    string    Path within the volume from which the container's volume should be mounted. Defaults to "" (volume's root).
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].volumeMounts.[N].subPathExpr
    string    Expanded path within the volume from which the container's volume should be mounted. Behaves similarly to SubPath but environment variable references $(VAR_NAME) are expanded using the container's environment. Defaults to "" (volume's root). SubPathExpr and SubPath are mutually exclusive.
  items.[N].spec.jobTemplate.spec.template.spec.containers.[N].workingDir
    string    Container's working directory. If not specified, the container runtime's default will be used, which might be configured in the container image. Cannot be updated.
  items.[N].spec.jobTemplate.spec.template.spec.dnsConfig.nameservers.[N]
    array<string>    A list of DNS name server IP addresses. This will be appended to the base nameservers generated from DNSPolicy. Duplicated nameservers will be removed.
  items.[N].spec.jobTemplate.spec.template.spec.dnsConfig.options.[N].name
    string    Required.
  items.[N].spec.jobTemplate.spec.template.spec.dnsConfig.options.[N].value
    string    value is the value of the option
  items.[N].spec.jobTemplate.spec.template.spec.dnsConfig.searches.[N]
    array<string>    A list of DNS search domains for host-name lookup. This will be appended to the base search paths generated from DNSPolicy. Duplicated search paths will be removed.
  items.[N].spec.jobTemplate.spec.template.spec.dnsPolicy
    string    Set DNS policy for the pod. Defaults to "ClusterFirst". Valid values are 'ClusterFirstWithHostNet', 'ClusterFirst', 'Default' or 'None'. DNS parameters given in DNSConfig will be merged with the policy selected with DNSPolicy. To have DNS options set along with hostNetwork, you have to specify DNS policy explicitly to 'ClusterFirstWithHostNet'.
  items.[N].spec.jobTemplate.spec.template.spec.enableServiceLinks
    boolean    EnableServiceLinks indicates whether information about services should be injected into pod's environment variables, matching the syntax of Docker links. Optional: Defaults to true.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].args.[N]
    array<string>    Arguments to the entrypoint. The docker image's CMD is used if this is not provided. Variable references $(VAR_NAME) are expanded using the container's environment. If a variable cannot be resolved, the reference in the input string will be unchanged. The $(VAR_NAME) syntax can be escaped with a double $$, ie: $$(VAR_NAME). Escaped references will never be expanded, regardless of whether the variable exists or not. Cannot be updated. More info: https://kubernetes.io/docs/tasks/inject-data-application/define-command-argument-container/#running-a-command-in-a-shell
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].command.[N]
    array<string>    Entrypoint array. Not executed within a shell. The docker image's ENTRYPOINT is used if this is not provided. Variable references $(VAR_NAME) are expanded using the container's environment. If a variable cannot be resolved, the reference in the input string will be unchanged. The $(VAR_NAME) syntax can be escaped with a double $$, ie: $$(VAR_NAME). Escaped references will never be expanded, regardless of whether the variable exists or not. Cannot be updated. More info: https://kubernetes.io/docs/tasks/inject-data-application/define-command-argument-container/#running-a-command-in-a-shell
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].env.[N].name
    string    Name of the environment variable. Must be a C_IDENTIFIER.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].env.[N].value
    string    Variable references $(VAR_NAME) are expanded using the previous defined environment variables in the container and any service environment variables. If a variable cannot be resolved, the reference in the input string will be unchanged. The $(VAR_NAME) syntax can be escaped with a double $$, ie: $$(VAR_NAME). Escaped references will never be expanded, regardless of whether the variable exists or not. Defaults to "".
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].env.[N].valueFrom.configMapKeyRef.key
    string    The key to select.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].env.[N].valueFrom.configMapKeyRef.name
    string    Name of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].env.[N].valueFrom.configMapKeyRef.optional
    boolean    Specify whether the ConfigMap or its key must be defined
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].env.[N].valueFrom.fieldRef.apiVersion
    string    Version of the schema the FieldPath is written in terms of, defaults to "v1".
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].env.[N].valueFrom.fieldRef.fieldPath
    string    Path of the field to select in the specified API version.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].env.[N].valueFrom.resourceFieldRef.containerName
    string    Container name: required for volumes, optional for env vars
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].env.[N].valueFrom.resourceFieldRef.divisor
    string    Quantity is a fixed-point representation of a number. It provides convenient marshaling/unmarshaling in JSON and YAML, in addition to String() and AsInt64() accessors.
    
    The serialization format is:
    
    <quantity>        ::= <signedNumber><suffix>
      (Note that <suffix> may be empty, from the "" case in <decimalSI>.)
    <digit>           ::= 0 | 1 | ... | 9 <digits>          ::= <digit> | <digit><digits> <number>          ::= <digits> | <digits>.<digits> | <digits>. | .<digits> <sign>            ::= "+" | "-" <signedNumber>    ::= <number> | <sign><number> <suffix>          ::= <binarySI> | <decimalExponent> | <decimalSI> <binarySI>        ::= Ki | Mi | Gi | Ti | Pi | Ei
      (International System of units; See: http://physics.nist.gov/cuu/Units/binary.html)
    <decimalSI>       ::= m | "" | k | M | G | T | P | E
      (Note that 1024 = 1Ki but 1000 = 1k; I didn't choose the capitalization.)
    <decimalExponent> ::= "e" <signedNumber> | "E" <signedNumber>
    
    No matter which of the three exponent forms is used, no quantity may represent a number greater than 2^63-1 in magnitude, nor may it have more than 3 decimal places. Numbers larger or more precise will be capped or rounded up. (E.g.: 0.1m will rounded up to 1m.) This may be extended in the future if we require larger or smaller quantities.
    
    When a Quantity is parsed from a string, it will remember the type of suffix it had, and will use the same type again when it is serialized.
    
    Before serializing, Quantity will be put in "canonical form". This means that Exponent/suffix will be adjusted up or down (with a corresponding increase or decrease in Mantissa) such that:
      a. No precision is lost
      b. No fractional digits will be emitted
      c. The exponent (or suffix) is as large as possible.
    The sign will be omitted unless the number is negative.
    
    Examples:
      1.5 will be serialized as "1500m"
      1.5Gi will be serialized as "1536Mi"
    
    Note that the quantity will NEVER be internally represented by a floating point number. That is the whole point of this exercise.
    
    Non-canonical values will still parse as long as they are well formed, but will be re-emitted in their canonical form. (So always use canonical form, or don't diff.)
    
    This format is intended to make it difficult to use these numbers without writing some sort of special handling code in the hopes that that will cause implementors to also use a fixed point implementation.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].env.[N].valueFrom.resourceFieldRef.resource
    string    Required: resource to select
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].env.[N].valueFrom.secretKeyRef.key
    string    The key of the secret to select from.  Must be a valid secret key.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].env.[N].valueFrom.secretKeyRef.name
    string    Name of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].env.[N].valueFrom.secretKeyRef.optional
    boolean    Specify whether the Secret or its key must be defined
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].envFrom.[N].configMapRef.name
    string    Name of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].envFrom.[N].configMapRef.optional
    boolean    Specify whether the ConfigMap must be defined
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].envFrom.[N].prefix
    string    An optional identifier to prepend to each key in the ConfigMap. Must be a C_IDENTIFIER.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].envFrom.[N].secretRef.name
    string    Name of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].envFrom.[N].secretRef.optional
    boolean    Specify whether the Secret must be defined
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].image
    string    Docker image name. More info: https://kubernetes.io/docs/concepts/containers/images
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].imagePullPolicy
    string    Image pull policy. One of Always, Never, IfNotPresent. Defaults to Always if :latest tag is specified, or IfNotPresent otherwise. Cannot be updated. More info: https://kubernetes.io/docs/concepts/containers/images#updating-images
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].lifecycle.postStart.exec.command.[N]
    array<string>    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].lifecycle.postStart.httpGet.host
    string    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].lifecycle.postStart.httpGet.httpHeaders.[N].name
    string    The header field name
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].lifecycle.postStart.httpGet.httpHeaders.[N].value
    string    The header field value
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].lifecycle.postStart.httpGet.path
    string    Path to access on the HTTP server.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].lifecycle.postStart.httpGet.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].lifecycle.postStart.httpGet.scheme
    string    Scheme to use for connecting to the host. Defaults to HTTP.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].lifecycle.postStart.tcpSocket.host
    string    Optional: Host name to connect to, defaults to the pod IP.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].lifecycle.postStart.tcpSocket.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].lifecycle.preStop.exec.command.[N]
    array<string>    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].lifecycle.preStop.httpGet.host
    string    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].lifecycle.preStop.httpGet.httpHeaders.[N].name
    string    The header field name
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].lifecycle.preStop.httpGet.httpHeaders.[N].value
    string    The header field value
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].lifecycle.preStop.httpGet.path
    string    Path to access on the HTTP server.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].lifecycle.preStop.httpGet.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].lifecycle.preStop.httpGet.scheme
    string    Scheme to use for connecting to the host. Defaults to HTTP.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].lifecycle.preStop.tcpSocket.host
    string    Optional: Host name to connect to, defaults to the pod IP.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].lifecycle.preStop.tcpSocket.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].livenessProbe.exec.command.[N]
    array<string>    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].livenessProbe.failureThreshold
    integer    Minimum consecutive failures for the probe to be considered failed after having succeeded. Defaults to 3. Minimum value is 1.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].livenessProbe.httpGet.host
    string    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].livenessProbe.httpGet.httpHeaders.[N].name
    string    The header field name
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].livenessProbe.httpGet.httpHeaders.[N].value
    string    The header field value
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].livenessProbe.httpGet.path
    string    Path to access on the HTTP server.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].livenessProbe.httpGet.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].livenessProbe.httpGet.scheme
    string    Scheme to use for connecting to the host. Defaults to HTTP.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].livenessProbe.initialDelaySeconds
    integer    Number of seconds after the container has started before liveness probes are initiated. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].livenessProbe.periodSeconds
    integer    How often (in seconds) to perform the probe. Default to 10 seconds. Minimum value is 1.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].livenessProbe.successThreshold
    integer    Minimum consecutive successes for the probe to be considered successful after having failed. Defaults to 1. Must be 1 for liveness and startup. Minimum value is 1.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].livenessProbe.tcpSocket.host
    string    Optional: Host name to connect to, defaults to the pod IP.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].livenessProbe.tcpSocket.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].livenessProbe.timeoutSeconds
    integer    Number of seconds after which the probe times out. Defaults to 1 second. Minimum value is 1. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].name
    string    Name of the ephemeral container specified as a DNS_LABEL. This name must be unique among all containers, init containers and ephemeral containers.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].ports.[N].containerPort
    integer    Number of port to expose on the pod's IP address. This must be a valid port number, 0 < x < 65536.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].ports.[N].hostIP
    string    What host IP to bind the external port to.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].ports.[N].hostPort
    integer    Number of port to expose on the host. If specified, this must be a valid port number, 0 < x < 65536. If HostNetwork is specified, this must match ContainerPort. Most containers do not need this.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].ports.[N].name
    string    If specified, this must be an IANA_SVC_NAME and unique within the pod. Each named port in a pod must have a unique name. Name for the port that can be referred to by services.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].ports.[N].protocol
    string    Protocol for port. Must be UDP, TCP, or SCTP. Defaults to "TCP".
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].readinessProbe.exec.command.[N]
    array<string>    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].readinessProbe.failureThreshold
    integer    Minimum consecutive failures for the probe to be considered failed after having succeeded. Defaults to 3. Minimum value is 1.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].readinessProbe.httpGet.host
    string    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].readinessProbe.httpGet.httpHeaders.[N].name
    string    The header field name
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].readinessProbe.httpGet.httpHeaders.[N].value
    string    The header field value
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].readinessProbe.httpGet.path
    string    Path to access on the HTTP server.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].readinessProbe.httpGet.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].readinessProbe.httpGet.scheme
    string    Scheme to use for connecting to the host. Defaults to HTTP.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].readinessProbe.initialDelaySeconds
    integer    Number of seconds after the container has started before liveness probes are initiated. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].readinessProbe.periodSeconds
    integer    How often (in seconds) to perform the probe. Default to 10 seconds. Minimum value is 1.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].readinessProbe.successThreshold
    integer    Minimum consecutive successes for the probe to be considered successful after having failed. Defaults to 1. Must be 1 for liveness and startup. Minimum value is 1.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].readinessProbe.tcpSocket.host
    string    Optional: Host name to connect to, defaults to the pod IP.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].readinessProbe.tcpSocket.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].readinessProbe.timeoutSeconds
    integer    Number of seconds after which the probe times out. Defaults to 1 second. Minimum value is 1. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].resources.limits.{*}
    string    Limits describes the maximum amount of compute resources allowed. More info: https://kubernetes.io/docs/concepts/configuration/manage-compute-resources-container/
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].resources.requests.{*}
    string    Requests describes the minimum amount of compute resources required. If Requests is omitted for a container, it defaults to Limits if that is explicitly specified, otherwise to an implementation-defined value. More info: https://kubernetes.io/docs/concepts/configuration/manage-compute-resources-container/
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].securityContext.allowPrivilegeEscalation
    boolean    AllowPrivilegeEscalation controls whether a process can gain more privileges than its parent process. This bool directly controls if the no_new_privs flag will be set on the container process. AllowPrivilegeEscalation is true always when the container is: 1) run as Privileged 2) has CAP_SYS_ADMIN
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].securityContext.capabilities.add.[N]
    array<string>    Added capabilities
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].securityContext.capabilities.drop.[N]
    array<string>    Removed capabilities
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].securityContext.privileged
    boolean    Run container in privileged mode. Processes in privileged containers are essentially equivalent to root on the host. Defaults to false.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].securityContext.procMount
    string    procMount denotes the type of proc mount to use for the containers. The default is DefaultProcMount which uses the container runtime defaults for readonly paths and masked paths. This requires the ProcMountType feature flag to be enabled.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].securityContext.readOnlyRootFilesystem
    boolean    Whether this container has a read-only root filesystem. Default is false.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].securityContext.runAsGroup
    integer    The GID to run the entrypoint of the container process. Uses runtime default if unset. May also be set in PodSecurityContext.  If set in both SecurityContext and PodSecurityContext, the value specified in SecurityContext takes precedence.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].securityContext.runAsNonRoot
    boolean    Indicates that the container must run as a non-root user. If true, the Kubelet will validate the image at runtime to ensure that it does not run as UID 0 (root) and fail to start the container if it does. If unset or false, no such validation will be performed. May also be set in PodSecurityContext.  If set in both SecurityContext and PodSecurityContext, the value specified in SecurityContext takes precedence.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].securityContext.runAsUser
    integer    The UID to run the entrypoint of the container process. Defaults to user specified in image metadata if unspecified. May also be set in PodSecurityContext.  If set in both SecurityContext and PodSecurityContext, the value specified in SecurityContext takes precedence.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].securityContext.seLinuxOptions.level
    string    Level is SELinux level label that applies to the container.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].securityContext.seLinuxOptions.role
    string    Role is a SELinux role label that applies to the container.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].securityContext.seLinuxOptions.type
    string    Type is a SELinux type label that applies to the container.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].securityContext.seLinuxOptions.user
    string    User is a SELinux user label that applies to the container.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].securityContext.seccompProfile.localhostProfile
    string    localhostProfile indicates a profile defined in a file on the node should be used. The profile must be preconfigured on the node to work. Must be a descending path, relative to the kubelet's configured seccomp profile location. Must only be set if type is "Localhost".
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].securityContext.seccompProfile.type
    string    type indicates which kind of seccomp profile will be applied. Valid options are:
    
    Localhost - a profile defined in a file on the node should be used. RuntimeDefault - the container runtime default profile should be used. Unconfined - no profile should be applied.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].securityContext.windowsOptions.gmsaCredentialSpec
    string    GMSACredentialSpec is where the GMSA admission webhook (https://github.com/kubernetes-sigs/windows-gmsa) inlines the contents of the GMSA credential spec named by the GMSACredentialSpecName field.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].securityContext.windowsOptions.gmsaCredentialSpecName
    string    GMSACredentialSpecName is the name of the GMSA credential spec to use.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].securityContext.windowsOptions.runAsUserName
    string    The UserName in Windows to run the entrypoint of the container process. Defaults to the user specified in image metadata if unspecified. May also be set in PodSecurityContext. If set in both SecurityContext and PodSecurityContext, the value specified in SecurityContext takes precedence.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].startupProbe.exec.command.[N]
    array<string>    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].startupProbe.failureThreshold
    integer    Minimum consecutive failures for the probe to be considered failed after having succeeded. Defaults to 3. Minimum value is 1.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].startupProbe.httpGet.host
    string    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].startupProbe.httpGet.httpHeaders.[N].name
    string    The header field name
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].startupProbe.httpGet.httpHeaders.[N].value
    string    The header field value
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].startupProbe.httpGet.path
    string    Path to access on the HTTP server.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].startupProbe.httpGet.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].startupProbe.httpGet.scheme
    string    Scheme to use for connecting to the host. Defaults to HTTP.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].startupProbe.initialDelaySeconds
    integer    Number of seconds after the container has started before liveness probes are initiated. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].startupProbe.periodSeconds
    integer    How often (in seconds) to perform the probe. Default to 10 seconds. Minimum value is 1.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].startupProbe.successThreshold
    integer    Minimum consecutive successes for the probe to be considered successful after having failed. Defaults to 1. Must be 1 for liveness and startup. Minimum value is 1.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].startupProbe.tcpSocket.host
    string    Optional: Host name to connect to, defaults to the pod IP.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].startupProbe.tcpSocket.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].startupProbe.timeoutSeconds
    integer    Number of seconds after which the probe times out. Defaults to 1 second. Minimum value is 1. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].stdin
    boolean    Whether this container should allocate a buffer for stdin in the container runtime. If this is not set, reads from stdin in the container will always result in EOF. Default is false.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].stdinOnce
    boolean    Whether the container runtime should close the stdin channel after it has been opened by a single attach. When stdin is true the stdin stream will remain open across multiple attach sessions. If stdinOnce is set to true, stdin is opened on container start, is empty until the first client attaches to stdin, and then remains open and accepts data until the client disconnects, at which time stdin is closed and remains closed until the container is restarted. If this flag is false, a container processes that reads from stdin will never receive an EOF. Default is false
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].targetContainerName
    string    If set, the name of the container from PodSpec that this ephemeral container targets. The ephemeral container will be run in the namespaces (IPC, PID, etc) of this container. If not set then the ephemeral container is run in whatever namespaces are shared for the pod. Note that the container runtime must support this feature.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].terminationMessagePath
    string    Optional: Path at which the file to which the container's termination message will be written is mounted into the container's filesystem. Message written is intended to be brief final status, such as an assertion failure message. Will be truncated by the node if greater than 4096 bytes. The total message length across all containers will be limited to 12kb. Defaults to /dev/termination-log. Cannot be updated.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].terminationMessagePolicy
    string    Indicate how the termination message should be populated. File will use the contents of terminationMessagePath to populate the container status message on both success and failure. FallbackToLogsOnError will use the last chunk of container log output if the termination message file is empty and the container exited with an error. The log output is limited to 2048 bytes or 80 lines, whichever is smaller. Defaults to File. Cannot be updated.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].tty
    boolean    Whether this container should allocate a TTY for itself, also requires 'stdin' to be true. Default is false.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].volumeDevices.[N].devicePath
    string    devicePath is the path inside of the container that the device will be mapped to.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].volumeDevices.[N].name
    string    name must match the name of a persistentVolumeClaim in the pod
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].volumeMounts.[N].extendPathMode
    string    Extend the volume path by appending the pod metadata to the path according to specified  pattern. which provide a way of directory isolation and  help prevent the writing conflict between different pods.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].volumeMounts.[N].mountPath
    string    Path within the container at which the volume should be mounted.  Must not contain ':'.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].volumeMounts.[N].mountPropagation
    string    mountPropagation determines how mounts are propagated from the host to container and the other way around. When not set, MountPropagationNone is used. This field is beta in 1.10.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].volumeMounts.[N].name
    string    This must match the Name of a Volume.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].volumeMounts.[N].policy.logs.annotations.{*}
    string    Annotations for log.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].volumeMounts.[N].policy.logs.rotate
    string    Rotate strategy, including 'Daily' 'Hourly' 'Weekly'.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].volumeMounts.[N].readOnly
    boolean    Mounted read-only if true, read-write otherwise (false or unspecified). Defaults to false.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].volumeMounts.[N].subPath
    string    Path within the volume from which the container's volume should be mounted. Defaults to "" (volume's root).
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].volumeMounts.[N].subPathExpr
    string    Expanded path within the volume from which the container's volume should be mounted. Behaves similarly to SubPath but environment variable references $(VAR_NAME) are expanded using the container's environment. Defaults to "" (volume's root). SubPathExpr and SubPath are mutually exclusive.
  items.[N].spec.jobTemplate.spec.template.spec.ephemeralContainers.[N].workingDir
    string    Container's working directory. If not specified, the container runtime's default will be used, which might be configured in the container image. Cannot be updated.
  items.[N].spec.jobTemplate.spec.template.spec.hostAliases.[N].hostnames.[N]
    array<string>    Hostnames for the above IP address.
  items.[N].spec.jobTemplate.spec.template.spec.hostAliases.[N].ip
    string    IP address of the host file entry.
  items.[N].spec.jobTemplate.spec.template.spec.hostIPC
    boolean    Use the host's ipc namespace. Optional: Default to false.
  items.[N].spec.jobTemplate.spec.template.spec.hostNetwork
    boolean    Host networking requested for this pod. Use the host's network namespace. If this option is set, the ports that will be used must be specified. Default to false.
  items.[N].spec.jobTemplate.spec.template.spec.hostPID
    boolean    Use the host's pid namespace. Optional: Default to false.
  items.[N].spec.jobTemplate.spec.template.spec.hostname
    string    Specifies the hostname of the Pod If not specified, the pod's hostname will be set to a system-defined value.
  items.[N].spec.jobTemplate.spec.template.spec.imagePullSecrets.[N].name
    string    Name of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].args.[N]
    array<string>    Arguments to the entrypoint. The docker image's CMD is used if this is not provided. Variable references $(VAR_NAME) are expanded using the container's environment. If a variable cannot be resolved, the reference in the input string will be unchanged. The $(VAR_NAME) syntax can be escaped with a double $$, ie: $$(VAR_NAME). Escaped references will never be expanded, regardless of whether the variable exists or not. Cannot be updated. More info: https://kubernetes.io/docs/tasks/inject-data-application/define-command-argument-container/#running-a-command-in-a-shell
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].command.[N]
    array<string>    Entrypoint array. Not executed within a shell. The docker image's ENTRYPOINT is used if this is not provided. Variable references $(VAR_NAME) are expanded using the container's environment. If a variable cannot be resolved, the reference in the input string will be unchanged. The $(VAR_NAME) syntax can be escaped with a double $$, ie: $$(VAR_NAME). Escaped references will never be expanded, regardless of whether the variable exists or not. Cannot be updated. More info: https://kubernetes.io/docs/tasks/inject-data-application/define-command-argument-container/#running-a-command-in-a-shell
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].env.[N].name
    string    Name of the environment variable. Must be a C_IDENTIFIER.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].env.[N].value
    string    Variable references $(VAR_NAME) are expanded using the previous defined environment variables in the container and any service environment variables. If a variable cannot be resolved, the reference in the input string will be unchanged. The $(VAR_NAME) syntax can be escaped with a double $$, ie: $$(VAR_NAME). Escaped references will never be expanded, regardless of whether the variable exists or not. Defaults to "".
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].env.[N].valueFrom.configMapKeyRef.key
    string    The key to select.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].env.[N].valueFrom.configMapKeyRef.name
    string    Name of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].env.[N].valueFrom.configMapKeyRef.optional
    boolean    Specify whether the ConfigMap or its key must be defined
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].env.[N].valueFrom.fieldRef.apiVersion
    string    Version of the schema the FieldPath is written in terms of, defaults to "v1".
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].env.[N].valueFrom.fieldRef.fieldPath
    string    Path of the field to select in the specified API version.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].env.[N].valueFrom.resourceFieldRef.containerName
    string    Container name: required for volumes, optional for env vars
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].env.[N].valueFrom.resourceFieldRef.divisor
    string    Quantity is a fixed-point representation of a number. It provides convenient marshaling/unmarshaling in JSON and YAML, in addition to String() and AsInt64() accessors.
    
    The serialization format is:
    
    <quantity>        ::= <signedNumber><suffix>
      (Note that <suffix> may be empty, from the "" case in <decimalSI>.)
    <digit>           ::= 0 | 1 | ... | 9 <digits>          ::= <digit> | <digit><digits> <number>          ::= <digits> | <digits>.<digits> | <digits>. | .<digits> <sign>            ::= "+" | "-" <signedNumber>    ::= <number> | <sign><number> <suffix>          ::= <binarySI> | <decimalExponent> | <decimalSI> <binarySI>        ::= Ki | Mi | Gi | Ti | Pi | Ei
      (International System of units; See: http://physics.nist.gov/cuu/Units/binary.html)
    <decimalSI>       ::= m | "" | k | M | G | T | P | E
      (Note that 1024 = 1Ki but 1000 = 1k; I didn't choose the capitalization.)
    <decimalExponent> ::= "e" <signedNumber> | "E" <signedNumber>
    
    No matter which of the three exponent forms is used, no quantity may represent a number greater than 2^63-1 in magnitude, nor may it have more than 3 decimal places. Numbers larger or more precise will be capped or rounded up. (E.g.: 0.1m will rounded up to 1m.) This may be extended in the future if we require larger or smaller quantities.
    
    When a Quantity is parsed from a string, it will remember the type of suffix it had, and will use the same type again when it is serialized.
    
    Before serializing, Quantity will be put in "canonical form". This means that Exponent/suffix will be adjusted up or down (with a corresponding increase or decrease in Mantissa) such that:
      a. No precision is lost
      b. No fractional digits will be emitted
      c. The exponent (or suffix) is as large as possible.
    The sign will be omitted unless the number is negative.
    
    Examples:
      1.5 will be serialized as "1500m"
      1.5Gi will be serialized as "1536Mi"
    
    Note that the quantity will NEVER be internally represented by a floating point number. That is the whole point of this exercise.
    
    Non-canonical values will still parse as long as they are well formed, but will be re-emitted in their canonical form. (So always use canonical form, or don't diff.)
    
    This format is intended to make it difficult to use these numbers without writing some sort of special handling code in the hopes that that will cause implementors to also use a fixed point implementation.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].env.[N].valueFrom.resourceFieldRef.resource
    string    Required: resource to select
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].env.[N].valueFrom.secretKeyRef.key
    string    The key of the secret to select from.  Must be a valid secret key.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].env.[N].valueFrom.secretKeyRef.name
    string    Name of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].env.[N].valueFrom.secretKeyRef.optional
    boolean    Specify whether the Secret or its key must be defined
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].envFrom.[N].configMapRef.name
    string    Name of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].envFrom.[N].configMapRef.optional
    boolean    Specify whether the ConfigMap must be defined
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].envFrom.[N].prefix
    string    An optional identifier to prepend to each key in the ConfigMap. Must be a C_IDENTIFIER.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].envFrom.[N].secretRef.name
    string    Name of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].envFrom.[N].secretRef.optional
    boolean    Specify whether the Secret must be defined
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].image
    string    Docker image name. More info: https://kubernetes.io/docs/concepts/containers/images This field is optional to allow higher level config management to default or override container images in workload controllers like Deployments and StatefulSets.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].imagePullPolicy
    string    Image pull policy. One of Always, Never, IfNotPresent. Defaults to Always if :latest tag is specified, or IfNotPresent otherwise. Cannot be updated. More info: https://kubernetes.io/docs/concepts/containers/images#updating-images
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].lifecycle.postStart.exec.command.[N]
    array<string>    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].lifecycle.postStart.httpGet.host
    string    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].lifecycle.postStart.httpGet.httpHeaders.[N].name
    string    The header field name
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].lifecycle.postStart.httpGet.httpHeaders.[N].value
    string    The header field value
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].lifecycle.postStart.httpGet.path
    string    Path to access on the HTTP server.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].lifecycle.postStart.httpGet.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].lifecycle.postStart.httpGet.scheme
    string    Scheme to use for connecting to the host. Defaults to HTTP.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].lifecycle.postStart.tcpSocket.host
    string    Optional: Host name to connect to, defaults to the pod IP.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].lifecycle.postStart.tcpSocket.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].lifecycle.preStop.exec.command.[N]
    array<string>    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].lifecycle.preStop.httpGet.host
    string    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].lifecycle.preStop.httpGet.httpHeaders.[N].name
    string    The header field name
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].lifecycle.preStop.httpGet.httpHeaders.[N].value
    string    The header field value
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].lifecycle.preStop.httpGet.path
    string    Path to access on the HTTP server.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].lifecycle.preStop.httpGet.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].lifecycle.preStop.httpGet.scheme
    string    Scheme to use for connecting to the host. Defaults to HTTP.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].lifecycle.preStop.tcpSocket.host
    string    Optional: Host name to connect to, defaults to the pod IP.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].lifecycle.preStop.tcpSocket.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].livenessProbe.exec.command.[N]
    array<string>    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].livenessProbe.failureThreshold
    integer    Minimum consecutive failures for the probe to be considered failed after having succeeded. Defaults to 3. Minimum value is 1.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].livenessProbe.httpGet.host
    string    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].livenessProbe.httpGet.httpHeaders.[N].name
    string    The header field name
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].livenessProbe.httpGet.httpHeaders.[N].value
    string    The header field value
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].livenessProbe.httpGet.path
    string    Path to access on the HTTP server.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].livenessProbe.httpGet.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].livenessProbe.httpGet.scheme
    string    Scheme to use for connecting to the host. Defaults to HTTP.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].livenessProbe.initialDelaySeconds
    integer    Number of seconds after the container has started before liveness probes are initiated. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].livenessProbe.periodSeconds
    integer    How often (in seconds) to perform the probe. Default to 10 seconds. Minimum value is 1.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].livenessProbe.successThreshold
    integer    Minimum consecutive successes for the probe to be considered successful after having failed. Defaults to 1. Must be 1 for liveness and startup. Minimum value is 1.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].livenessProbe.tcpSocket.host
    string    Optional: Host name to connect to, defaults to the pod IP.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].livenessProbe.tcpSocket.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].livenessProbe.timeoutSeconds
    integer    Number of seconds after which the probe times out. Defaults to 1 second. Minimum value is 1. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].name
    string    Name of the container specified as a DNS_LABEL. Each container in a pod must have a unique name (DNS_LABEL). Cannot be updated.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].ports.[N].containerPort
    integer    Number of port to expose on the pod's IP address. This must be a valid port number, 0 < x < 65536.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].ports.[N].hostIP
    string    What host IP to bind the external port to.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].ports.[N].hostPort
    integer    Number of port to expose on the host. If specified, this must be a valid port number, 0 < x < 65536. If HostNetwork is specified, this must match ContainerPort. Most containers do not need this.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].ports.[N].name
    string    If specified, this must be an IANA_SVC_NAME and unique within the pod. Each named port in a pod must have a unique name. Name for the port that can be referred to by services.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].ports.[N].protocol
    string    Protocol for port. Must be UDP, TCP, or SCTP. Defaults to "TCP".
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].readinessProbe.exec.command.[N]
    array<string>    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].readinessProbe.failureThreshold
    integer    Minimum consecutive failures for the probe to be considered failed after having succeeded. Defaults to 3. Minimum value is 1.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].readinessProbe.httpGet.host
    string    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].readinessProbe.httpGet.httpHeaders.[N].name
    string    The header field name
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].readinessProbe.httpGet.httpHeaders.[N].value
    string    The header field value
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].readinessProbe.httpGet.path
    string    Path to access on the HTTP server.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].readinessProbe.httpGet.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].readinessProbe.httpGet.scheme
    string    Scheme to use for connecting to the host. Defaults to HTTP.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].readinessProbe.initialDelaySeconds
    integer    Number of seconds after the container has started before liveness probes are initiated. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].readinessProbe.periodSeconds
    integer    How often (in seconds) to perform the probe. Default to 10 seconds. Minimum value is 1.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].readinessProbe.successThreshold
    integer    Minimum consecutive successes for the probe to be considered successful after having failed. Defaults to 1. Must be 1 for liveness and startup. Minimum value is 1.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].readinessProbe.tcpSocket.host
    string    Optional: Host name to connect to, defaults to the pod IP.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].readinessProbe.tcpSocket.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].readinessProbe.timeoutSeconds
    integer    Number of seconds after which the probe times out. Defaults to 1 second. Minimum value is 1. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].resources.limits.{*}
    string    Limits describes the maximum amount of compute resources allowed. More info: https://kubernetes.io/docs/concepts/configuration/manage-compute-resources-container/
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].resources.requests.{*}
    string    Requests describes the minimum amount of compute resources required. If Requests is omitted for a container, it defaults to Limits if that is explicitly specified, otherwise to an implementation-defined value. More info: https://kubernetes.io/docs/concepts/configuration/manage-compute-resources-container/
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].securityContext.allowPrivilegeEscalation
    boolean    AllowPrivilegeEscalation controls whether a process can gain more privileges than its parent process. This bool directly controls if the no_new_privs flag will be set on the container process. AllowPrivilegeEscalation is true always when the container is: 1) run as Privileged 2) has CAP_SYS_ADMIN
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].securityContext.capabilities.add.[N]
    array<string>    Added capabilities
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].securityContext.capabilities.drop.[N]
    array<string>    Removed capabilities
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].securityContext.privileged
    boolean    Run container in privileged mode. Processes in privileged containers are essentially equivalent to root on the host. Defaults to false.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].securityContext.procMount
    string    procMount denotes the type of proc mount to use for the containers. The default is DefaultProcMount which uses the container runtime defaults for readonly paths and masked paths. This requires the ProcMountType feature flag to be enabled.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].securityContext.readOnlyRootFilesystem
    boolean    Whether this container has a read-only root filesystem. Default is false.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].securityContext.runAsGroup
    integer    The GID to run the entrypoint of the container process. Uses runtime default if unset. May also be set in PodSecurityContext.  If set in both SecurityContext and PodSecurityContext, the value specified in SecurityContext takes precedence.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].securityContext.runAsNonRoot
    boolean    Indicates that the container must run as a non-root user. If true, the Kubelet will validate the image at runtime to ensure that it does not run as UID 0 (root) and fail to start the container if it does. If unset or false, no such validation will be performed. May also be set in PodSecurityContext.  If set in both SecurityContext and PodSecurityContext, the value specified in SecurityContext takes precedence.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].securityContext.runAsUser
    integer    The UID to run the entrypoint of the container process. Defaults to user specified in image metadata if unspecified. May also be set in PodSecurityContext.  If set in both SecurityContext and PodSecurityContext, the value specified in SecurityContext takes precedence.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].securityContext.seLinuxOptions.level
    string    Level is SELinux level label that applies to the container.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].securityContext.seLinuxOptions.role
    string    Role is a SELinux role label that applies to the container.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].securityContext.seLinuxOptions.type
    string    Type is a SELinux type label that applies to the container.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].securityContext.seLinuxOptions.user
    string    User is a SELinux user label that applies to the container.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].securityContext.seccompProfile.localhostProfile
    string    localhostProfile indicates a profile defined in a file on the node should be used. The profile must be preconfigured on the node to work. Must be a descending path, relative to the kubelet's configured seccomp profile location. Must only be set if type is "Localhost".
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].securityContext.seccompProfile.type
    string    type indicates which kind of seccomp profile will be applied. Valid options are:
    
    Localhost - a profile defined in a file on the node should be used. RuntimeDefault - the container runtime default profile should be used. Unconfined - no profile should be applied.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].securityContext.windowsOptions.gmsaCredentialSpec
    string    GMSACredentialSpec is where the GMSA admission webhook (https://github.com/kubernetes-sigs/windows-gmsa) inlines the contents of the GMSA credential spec named by the GMSACredentialSpecName field.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].securityContext.windowsOptions.gmsaCredentialSpecName
    string    GMSACredentialSpecName is the name of the GMSA credential spec to use.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].securityContext.windowsOptions.runAsUserName
    string    The UserName in Windows to run the entrypoint of the container process. Defaults to the user specified in image metadata if unspecified. May also be set in PodSecurityContext. If set in both SecurityContext and PodSecurityContext, the value specified in SecurityContext takes precedence.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].startupProbe.exec.command.[N]
    array<string>    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].startupProbe.failureThreshold
    integer    Minimum consecutive failures for the probe to be considered failed after having succeeded. Defaults to 3. Minimum value is 1.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].startupProbe.httpGet.host
    string    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].startupProbe.httpGet.httpHeaders.[N].name
    string    The header field name
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].startupProbe.httpGet.httpHeaders.[N].value
    string    The header field value
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].startupProbe.httpGet.path
    string    Path to access on the HTTP server.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].startupProbe.httpGet.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].startupProbe.httpGet.scheme
    string    Scheme to use for connecting to the host. Defaults to HTTP.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].startupProbe.initialDelaySeconds
    integer    Number of seconds after the container has started before liveness probes are initiated. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].startupProbe.periodSeconds
    integer    How often (in seconds) to perform the probe. Default to 10 seconds. Minimum value is 1.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].startupProbe.successThreshold
    integer    Minimum consecutive successes for the probe to be considered successful after having failed. Defaults to 1. Must be 1 for liveness and startup. Minimum value is 1.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].startupProbe.tcpSocket.host
    string    Optional: Host name to connect to, defaults to the pod IP.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].startupProbe.tcpSocket.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].startupProbe.timeoutSeconds
    integer    Number of seconds after which the probe times out. Defaults to 1 second. Minimum value is 1. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].stdin
    boolean    Whether this container should allocate a buffer for stdin in the container runtime. If this is not set, reads from stdin in the container will always result in EOF. Default is false.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].stdinOnce
    boolean    Whether the container runtime should close the stdin channel after it has been opened by a single attach. When stdin is true the stdin stream will remain open across multiple attach sessions. If stdinOnce is set to true, stdin is opened on container start, is empty until the first client attaches to stdin, and then remains open and accepts data until the client disconnects, at which time stdin is closed and remains closed until the container is restarted. If this flag is false, a container processes that reads from stdin will never receive an EOF. Default is false
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].terminationMessagePath
    string    Optional: Path at which the file to which the container's termination message will be written is mounted into the container's filesystem. Message written is intended to be brief final status, such as an assertion failure message. Will be truncated by the node if greater than 4096 bytes. The total message length across all containers will be limited to 12kb. Defaults to /dev/termination-log. Cannot be updated.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].terminationMessagePolicy
    string    Indicate how the termination message should be populated. File will use the contents of terminationMessagePath to populate the container status message on both success and failure. FallbackToLogsOnError will use the last chunk of container log output if the termination message file is empty and the container exited with an error. The log output is limited to 2048 bytes or 80 lines, whichever is smaller. Defaults to File. Cannot be updated.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].tty
    boolean    Whether this container should allocate a TTY for itself, also requires 'stdin' to be true. Default is false.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].volumeDevices.[N].devicePath
    string    devicePath is the path inside of the container that the device will be mapped to.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].volumeDevices.[N].name
    string    name must match the name of a persistentVolumeClaim in the pod
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].volumeMounts.[N].extendPathMode
    string    Extend the volume path by appending the pod metadata to the path according to specified  pattern. which provide a way of directory isolation and  help prevent the writing conflict between different pods.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].volumeMounts.[N].mountPath
    string    Path within the container at which the volume should be mounted.  Must not contain ':'.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].volumeMounts.[N].mountPropagation
    string    mountPropagation determines how mounts are propagated from the host to container and the other way around. When not set, MountPropagationNone is used. This field is beta in 1.10.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].volumeMounts.[N].name
    string    This must match the Name of a Volume.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].volumeMounts.[N].policy.logs.annotations.{*}
    string    Annotations for log.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].volumeMounts.[N].policy.logs.rotate
    string    Rotate strategy, including 'Daily' 'Hourly' 'Weekly'.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].volumeMounts.[N].readOnly
    boolean    Mounted read-only if true, read-write otherwise (false or unspecified). Defaults to false.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].volumeMounts.[N].subPath
    string    Path within the volume from which the container's volume should be mounted. Defaults to "" (volume's root).
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].volumeMounts.[N].subPathExpr
    string    Expanded path within the volume from which the container's volume should be mounted. Behaves similarly to SubPath but environment variable references $(VAR_NAME) are expanded using the container's environment. Defaults to "" (volume's root). SubPathExpr and SubPath are mutually exclusive.
  items.[N].spec.jobTemplate.spec.template.spec.initContainers.[N].workingDir
    string    Container's working directory. If not specified, the container runtime's default will be used, which might be configured in the container image. Cannot be updated.
  items.[N].spec.jobTemplate.spec.template.spec.nodeName
    string    NodeName is a request to schedule this pod onto a specific node. If it is non-empty, the scheduler simply schedules this pod onto that node, assuming that it fits resource requirements.
  items.[N].spec.jobTemplate.spec.template.spec.nodeSelector.{*}
    string    NodeSelector is a selector which must be true for the pod to fit on a node. Selector which must match a node's labels for the pod to be scheduled on that node. More info: https://kubernetes.io/docs/concepts/configuration/assign-pod-node/
  items.[N].spec.jobTemplate.spec.template.spec.overhead.{*}
    string    Overhead represents the resource overhead associated with running a pod for a given RuntimeClass. This field will be autopopulated at admission time by the RuntimeClass admission controller. If the RuntimeClass admission controller is enabled, overhead must not be set in Pod create requests. The RuntimeClass admission controller will reject Pod create requests which have the overhead already set. If RuntimeClass is configured and selected in the PodSpec, Overhead will be set to the value defined in the corresponding RuntimeClass, otherwise it will remain unset and treated as zero. More info: https://git.k8s.io/enhancements/keps/sig-node/20190226-pod-overhead.md This field is alpha-level as of Kubernetes v1.16, and is only honored by servers that enable the PodOverhead feature.
  items.[N].spec.jobTemplate.spec.template.spec.preemptionPolicy
    string    PreemptionPolicy is the Policy for preempting pods with lower priority. One of Never, PreemptLowerPriority. Defaults to PreemptLowerPriority if unset. This field is beta-level, gated by the NonPreemptingPriority feature-gate.
  items.[N].spec.jobTemplate.spec.template.spec.priority
    integer    The priority value. Various system components use this field to find the priority of the pod. When Priority Admission Controller is enabled, it prevents users from setting this field. The admission controller populates this field from PriorityClassName. The higher the value, the higher the priority.
  items.[N].spec.jobTemplate.spec.template.spec.priorityClassName
    string    If specified, indicates the pod's priority. "system-node-critical" and "system-cluster-critical" are two special keywords which indicate the highest priorities with the former being the highest priority. Any other name must be defined by creating a PriorityClass object with that name. If not specified, the pod priority will be default or zero if there is no default.
  items.[N].spec.jobTemplate.spec.template.spec.readinessGates.[N].conditionType
    string    ConditionType refers to a condition in the pod's condition list with matching type.
  items.[N].spec.jobTemplate.spec.template.spec.restartPolicy
    string    Restart policy for all containers within the pod. One of Always, OnFailure, Never. Default to Always. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle/#restart-policy
  items.[N].spec.jobTemplate.spec.template.spec.runtimeClassName
    string    RuntimeClassName refers to a RuntimeClass object in the node.k8s.io group, which should be used to run this pod.  If no RuntimeClass resource matches the named class, the pod will not be run. If unset or empty, the "legacy" RuntimeClass will be used, which is an implicit class with an empty definition that uses the default runtime handler. More info: https://git.k8s.io/enhancements/keps/sig-node/runtime-class.md This is a beta feature as of Kubernetes v1.14.
  items.[N].spec.jobTemplate.spec.template.spec.schedulerName
    string    If specified, the pod will be dispatched by specified scheduler. If not specified, the pod will be dispatched by default scheduler.
  items.[N].spec.jobTemplate.spec.template.spec.securityContext.fsGroup
    integer    A special supplemental group that applies to all containers in a pod. Some volume types allow the Kubelet to change the ownership of that volume to be owned by the pod:
    
    1. The owning GID will be the FSGroup 2. The setgid bit is set (new files created in the volume will be owned by FSGroup) 3. The permission bits are OR'd with rw-rw----
    
    If unset, the Kubelet will not modify the ownership and permissions of any volume.
  items.[N].spec.jobTemplate.spec.template.spec.securityContext.fsGroupChangePolicy
    string    fsGroupChangePolicy defines behavior of changing ownership and permission of the volume before being exposed inside Pod. This field will only apply to volume types which support fsGroup based ownership(and permissions). It will have no effect on ephemeral volume types such as: secret, configmaps and emptydir. Valid values are "OnRootMismatch" and "Always". If not specified defaults to "Always".
  items.[N].spec.jobTemplate.spec.template.spec.securityContext.runAsGroup
    integer    The GID to run the entrypoint of the container process. Uses runtime default if unset. May also be set in SecurityContext.  If set in both SecurityContext and PodSecurityContext, the value specified in SecurityContext takes precedence for that container.
  items.[N].spec.jobTemplate.spec.template.spec.securityContext.runAsNonRoot
    boolean    Indicates that the container must run as a non-root user. If true, the Kubelet will validate the image at runtime to ensure that it does not run as UID 0 (root) and fail to start the container if it does. If unset or false, no such validation will be performed. May also be set in SecurityContext.  If set in both SecurityContext and PodSecurityContext, the value specified in SecurityContext takes precedence.
  items.[N].spec.jobTemplate.spec.template.spec.securityContext.runAsUser
    integer    The UID to run the entrypoint of the container process. Defaults to user specified in image metadata if unspecified. May also be set in SecurityContext.  If set in both SecurityContext and PodSecurityContext, the value specified in SecurityContext takes precedence for that container.
  items.[N].spec.jobTemplate.spec.template.spec.securityContext.seLinuxOptions.level
    string    Level is SELinux level label that applies to the container.
  items.[N].spec.jobTemplate.spec.template.spec.securityContext.seLinuxOptions.role
    string    Role is a SELinux role label that applies to the container.
  items.[N].spec.jobTemplate.spec.template.spec.securityContext.seLinuxOptions.type
    string    Type is a SELinux type label that applies to the container.
  items.[N].spec.jobTemplate.spec.template.spec.securityContext.seLinuxOptions.user
    string    User is a SELinux user label that applies to the container.
  items.[N].spec.jobTemplate.spec.template.spec.securityContext.seccompProfile.localhostProfile
    string    localhostProfile indicates a profile defined in a file on the node should be used. The profile must be preconfigured on the node to work. Must be a descending path, relative to the kubelet's configured seccomp profile location. Must only be set if type is "Localhost".
  items.[N].spec.jobTemplate.spec.template.spec.securityContext.seccompProfile.type
    string    type indicates which kind of seccomp profile will be applied. Valid options are:
    
    Localhost - a profile defined in a file on the node should be used. RuntimeDefault - the container runtime default profile should be used. Unconfined - no profile should be applied.
  items.[N].spec.jobTemplate.spec.template.spec.securityContext.supplementalGroups.[N]
    array<integer>    A list of groups applied to the first process run in each container, in addition to the container's primary GID.  If unspecified, no groups will be added to any container.
  items.[N].spec.jobTemplate.spec.template.spec.securityContext.sysctls.[N].name
    string    Name of a property to set
  items.[N].spec.jobTemplate.spec.template.spec.securityContext.sysctls.[N].value
    string    Value of a property to set
  items.[N].spec.jobTemplate.spec.template.spec.securityContext.windowsOptions.gmsaCredentialSpec
    string    GMSACredentialSpec is where the GMSA admission webhook (https://github.com/kubernetes-sigs/windows-gmsa) inlines the contents of the GMSA credential spec named by the GMSACredentialSpecName field.
  items.[N].spec.jobTemplate.spec.template.spec.securityContext.windowsOptions.gmsaCredentialSpecName
    string    GMSACredentialSpecName is the name of the GMSA credential spec to use.
  items.[N].spec.jobTemplate.spec.template.spec.securityContext.windowsOptions.runAsUserName
    string    The UserName in Windows to run the entrypoint of the container process. Defaults to the user specified in image metadata if unspecified. May also be set in PodSecurityContext. If set in both SecurityContext and PodSecurityContext, the value specified in SecurityContext takes precedence.
  items.[N].spec.jobTemplate.spec.template.spec.serviceAccount
    string    DeprecatedServiceAccount is a depreciated alias for ServiceAccountName. Deprecated: Use serviceAccountName instead.
  items.[N].spec.jobTemplate.spec.template.spec.serviceAccountName
    string    ServiceAccountName is the name of the ServiceAccount to use to run this pod. More info: https://kubernetes.io/docs/tasks/configure-pod-container/configure-service-account/
  items.[N].spec.jobTemplate.spec.template.spec.setHostnameAsFQDN
    boolean    If true the pod's hostname will be configured as the pod's FQDN, rather than the leaf name (the default). In Linux containers, this means setting the FQDN in the hostname field of the kernel (the nodename field of struct utsname). In Windows containers, this means setting the registry value of hostname for the registry key HKEY_LOCAL_MACHINE\SYSTEM\CurrentControlSet\Services\Tcpip\Parameters to FQDN. If a pod does not have FQDN, this has no effect. Default to false.
  items.[N].spec.jobTemplate.spec.template.spec.shareProcessNamespace
    boolean    Share a single process namespace between all of the containers in a pod. When this is set containers will be able to view and signal processes from other containers in the same pod, and the first process in each container will not be assigned PID 1. HostPID and ShareProcessNamespace cannot both be set. Optional: Default to false.
  items.[N].spec.jobTemplate.spec.template.spec.subdomain
    string    If specified, the fully qualified Pod hostname will be "<hostname>.<subdomain>.<pod namespace>.svc.<cluster domain>". If not specified, the pod will not have a domainname at all.
  items.[N].spec.jobTemplate.spec.template.spec.terminationGracePeriodSeconds
    integer    Optional duration in seconds the pod needs to terminate gracefully. May be decreased in delete request. Value must be non-negative integer. The value zero indicates delete immediately. If this value is nil, the default grace period will be used instead. The grace period is the duration in seconds after the processes running in the pod are sent a termination signal and the time when the processes are forcibly halted with a kill signal. Set this value longer than the expected cleanup time for your process. Defaults to 30 seconds.
  items.[N].spec.jobTemplate.spec.template.spec.tolerations.[N].effect
    string    Effect indicates the taint effect to match. Empty means match all taint effects. When specified, allowed values are NoSchedule, PreferNoSchedule and NoExecute.
  items.[N].spec.jobTemplate.spec.template.spec.tolerations.[N].key
    string    Key is the taint key that the toleration applies to. Empty means match all taint keys. If the key is empty, operator must be Exists; this combination means to match all values and all keys.
  items.[N].spec.jobTemplate.spec.template.spec.tolerations.[N].operator
    string    Operator represents a key's relationship to the value. Valid operators are Exists and Equal. Defaults to Equal. Exists is equivalent to wildcard for value, so that a pod can tolerate all taints of a particular category.
  items.[N].spec.jobTemplate.spec.template.spec.tolerations.[N].tolerationSeconds
    integer    TolerationSeconds represents the period of time the toleration (which must be of effect NoExecute, otherwise this field is ignored) tolerates the taint. By default, it is not set, which means tolerate the taint forever (do not evict). Zero and negative values will be treated as 0 (evict immediately) by the system.
  items.[N].spec.jobTemplate.spec.template.spec.tolerations.[N].value
    string    Value is the taint value the toleration matches to. If the operator is Exists, the value should be empty, otherwise just a regular string.
  items.[N].spec.jobTemplate.spec.template.spec.topologySpreadConstraints.[N].labelSelector.matchExpressions.[N].key
    string    key is the label key that the selector applies to.
  items.[N].spec.jobTemplate.spec.template.spec.topologySpreadConstraints.[N].labelSelector.matchExpressions.[N].operator
    string    operator represents a key's relationship to a set of values. Valid operators are In, NotIn, Exists and DoesNotExist.
  items.[N].spec.jobTemplate.spec.template.spec.topologySpreadConstraints.[N].labelSelector.matchExpressions.[N].values.[N]
    array<string>    values is an array of string values. If the operator is In or NotIn, the values array must be non-empty. If the operator is Exists or DoesNotExist, the values array must be empty. This array is replaced during a strategic merge patch.
  items.[N].spec.jobTemplate.spec.template.spec.topologySpreadConstraints.[N].labelSelector.matchLabels.{*}
    string    matchLabels is a map of {key,value} pairs. A single {key,value} in the matchLabels map is equivalent to an element of matchExpressions, whose key field is "key", the operator is "In", and the values array contains only "value". The requirements are ANDed.
  items.[N].spec.jobTemplate.spec.template.spec.topologySpreadConstraints.[N].maxSkew
    integer    MaxSkew describes the degree to which pods may be unevenly distributed. When `whenUnsatisfiable=DoNotSchedule`, it is the maximum permitted difference between the number of matching pods in the target topology and the global minimum. For example, in a 3-zone cluster, MaxSkew is set to 1, and pods with the same labelSelector spread as 1/1/0: | zone1 | zone2 | zone3 | |   P   |   P   |       | - if MaxSkew is 1, incoming pod can only be scheduled to zone3 to become 1/1/1; scheduling it onto zone1(zone2) would make the ActualSkew(2-0) on zone1(zone2) violate MaxSkew(1). - if MaxSkew is 2, incoming pod can be scheduled onto any zone. When `whenUnsatisfiable=ScheduleAnyway`, it is used to give higher precedence to topologies that satisfy it. It's a required field. Default value is 1 and 0 is not allowed.
  items.[N].spec.jobTemplate.spec.template.spec.topologySpreadConstraints.[N].topologyKey
    string    TopologyKey is the key of node labels. Nodes that have a label with this key and identical values are considered to be in the same topology. We consider each <key, value> as a "bucket", and try to put balanced number of pods into each bucket. It's a required field.
  items.[N].spec.jobTemplate.spec.template.spec.topologySpreadConstraints.[N].whenUnsatisfiable
    string    WhenUnsatisfiable indicates how to deal with a pod if it doesn't satisfy the spread constraint. - DoNotSchedule (default) tells the scheduler not to schedule it. - ScheduleAnyway tells the scheduler to schedule the pod in any location,
      but giving higher precedence to topologies that would help reduce the
      skew.
    A constraint is considered "Unsatisfiable" for an incoming pod if and only if every possible node assigment for that pod would violate "MaxSkew" on some topology. For example, in a 3-zone cluster, MaxSkew is set to 1, and pods with the same labelSelector spread as 3/1/1: | zone1 | zone2 | zone3 | | P P P |   P   |   P   | If WhenUnsatisfiable is set to DoNotSchedule, incoming pod can only be scheduled to zone2(zone3) to become 3/2/1(3/1/2) as ActualSkew(2-1) on zone2(zone3) satisfies MaxSkew(1). In other words, the cluster can still be imbalanced, but scheduler won't make it *more* imbalanced. It's a required field.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].awsElasticBlockStore.fsType
    string    Filesystem type of the volume that you want to mount. Tip: Ensure that the filesystem type is supported by the host operating system. Examples: "ext4", "xfs", "ntfs". Implicitly inferred to be "ext4" if unspecified. More info: https://kubernetes.io/docs/concepts/storage/volumes#awselasticblockstore
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].awsElasticBlockStore.partition
    integer    The partition in the volume that you want to mount. If omitted, the default is to mount by volume name. Examples: For volume /dev/sda1, you specify the partition as "1". Similarly, the volume partition for /dev/sda is "0" (or you can leave the property empty).
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].awsElasticBlockStore.readOnly
    boolean    Specify "true" to force and set the ReadOnly property in VolumeMounts to "true". If omitted, the default is "false". More info: https://kubernetes.io/docs/concepts/storage/volumes#awselasticblockstore
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].awsElasticBlockStore.volumeID
    string    Unique ID of the persistent disk resource in AWS (Amazon EBS volume). More info: https://kubernetes.io/docs/concepts/storage/volumes#awselasticblockstore
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].azureDisk.cachingMode
    string    Host Caching mode: None, Read Only, Read Write.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].azureDisk.diskName
    string    The Name of the data disk in the blob storage
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].azureDisk.diskURI
    string    The URI the data disk in the blob storage
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].azureDisk.fsType
    string    Filesystem type to mount. Must be a filesystem type supported by the host operating system. Ex. "ext4", "xfs", "ntfs". Implicitly inferred to be "ext4" if unspecified.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].azureDisk.kind
    string    Expected values Shared: multiple blob disks per storage account  Dedicated: single blob disk per storage account  Managed: azure managed data disk (only in managed availability set). defaults to shared
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].azureDisk.readOnly
    boolean    Defaults to false (read/write). ReadOnly here will force the ReadOnly setting in VolumeMounts.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].azureFile.readOnly
    boolean    Defaults to false (read/write). ReadOnly here will force the ReadOnly setting in VolumeMounts.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].azureFile.secretName
    string    the name of secret that contains Azure Storage Account Name and Key
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].azureFile.shareName
    string    Share Name
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].cephfs.monitors.[N]
    array<string>    Required: Monitors is a collection of Ceph monitors More info: https://examples.k8s.io/volumes/cephfs/README.md#how-to-use-it
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].cephfs.path
    string    Optional: Used as the mounted root, rather than the full Ceph tree, default is /
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].cephfs.readOnly
    boolean    Optional: Defaults to false (read/write). ReadOnly here will force the ReadOnly setting in VolumeMounts. More info: https://examples.k8s.io/volumes/cephfs/README.md#how-to-use-it
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].cephfs.secretFile
    string    Optional: SecretFile is the path to key ring for User, default is /etc/ceph/user.secret More info: https://examples.k8s.io/volumes/cephfs/README.md#how-to-use-it
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].cephfs.secretRef.name
    string    Name of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].cephfs.user
    string    Optional: User is the rados user name, default is admin More info: https://examples.k8s.io/volumes/cephfs/README.md#how-to-use-it
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].cinder.fsType
    string    Filesystem type to mount. Must be a filesystem type supported by the host operating system. Examples: "ext4", "xfs", "ntfs". Implicitly inferred to be "ext4" if unspecified. More info: https://examples.k8s.io/mysql-cinder-pd/README.md
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].cinder.readOnly
    boolean    Optional: Defaults to false (read/write). ReadOnly here will force the ReadOnly setting in VolumeMounts. More info: https://examples.k8s.io/mysql-cinder-pd/README.md
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].cinder.secretRef.name
    string    Name of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].cinder.volumeID
    string    volume id used to identify the volume in cinder. More info: https://examples.k8s.io/mysql-cinder-pd/README.md
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].configMap.defaultMode
    integer    Optional: mode bits used to set permissions on created files by default. Must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. Defaults to 0644. Directories within the path are not affected by this setting. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].configMap.items.[N].key
    string    The key to project.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].configMap.items.[N].mode
    integer    Optional: mode bits used to set permissions on this file. Must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. If not specified, the volume defaultMode will be used. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].configMap.items.[N].path
    string    The relative path of the file to map the key to. May not be an absolute path. May not contain the path element '..'. May not start with the string '..'.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].configMap.name
    string    Name of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].configMap.optional
    boolean    Specify whether the ConfigMap or its keys must be defined
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].csi.driver
    string    Driver is the name of the CSI driver that handles this volume. Consult with your admin for the correct name as registered in the cluster.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].csi.fsType
    string    Filesystem type to mount. Ex. "ext4", "xfs", "ntfs". If not provided, the empty value is passed to the associated CSI driver which will determine the default filesystem to apply.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].csi.nodePublishSecretRef.name
    string    Name of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].csi.readOnly
    boolean    Specifies a read-only configuration for the volume. Defaults to false (read/write).
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].csi.volumeAttributes.{*}
    string    VolumeAttributes stores driver-specific properties that are passed to the CSI driver. Consult your driver's documentation for supported values.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].downwardAPI.defaultMode
    integer    Optional: mode bits to use on created files by default. Must be a Optional: mode bits used to set permissions on created files by default. Must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. Defaults to 0644. Directories within the path are not affected by this setting. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].downwardAPI.items.[N].fieldRef.apiVersion
    string    Version of the schema the FieldPath is written in terms of, defaults to "v1".
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].downwardAPI.items.[N].fieldRef.fieldPath
    string    Path of the field to select in the specified API version.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].downwardAPI.items.[N].mode
    integer    Optional: mode bits used to set permissions on this file, must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. If not specified, the volume defaultMode will be used. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].downwardAPI.items.[N].path
    string    Required: Path is  the relative path name of the file to be created. Must not be absolute or contain the '..' path. Must be utf-8 encoded. The first item of the relative path must not start with '..'
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].downwardAPI.items.[N].resourceFieldRef.containerName
    string    Container name: required for volumes, optional for env vars
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].downwardAPI.items.[N].resourceFieldRef.divisor
    string    Quantity is a fixed-point representation of a number. It provides convenient marshaling/unmarshaling in JSON and YAML, in addition to String() and AsInt64() accessors.
    
    The serialization format is:
    
    <quantity>        ::= <signedNumber><suffix>
      (Note that <suffix> may be empty, from the "" case in <decimalSI>.)
    <digit>           ::= 0 | 1 | ... | 9 <digits>          ::= <digit> | <digit><digits> <number>          ::= <digits> | <digits>.<digits> | <digits>. | .<digits> <sign>            ::= "+" | "-" <signedNumber>    ::= <number> | <sign><number> <suffix>          ::= <binarySI> | <decimalExponent> | <decimalSI> <binarySI>        ::= Ki | Mi | Gi | Ti | Pi | Ei
      (International System of units; See: http://physics.nist.gov/cuu/Units/binary.html)
    <decimalSI>       ::= m | "" | k | M | G | T | P | E
      (Note that 1024 = 1Ki but 1000 = 1k; I didn't choose the capitalization.)
    <decimalExponent> ::= "e" <signedNumber> | "E" <signedNumber>
    
    No matter which of the three exponent forms is used, no quantity may represent a number greater than 2^63-1 in magnitude, nor may it have more than 3 decimal places. Numbers larger or more precise will be capped or rounded up. (E.g.: 0.1m will rounded up to 1m.) This may be extended in the future if we require larger or smaller quantities.
    
    When a Quantity is parsed from a string, it will remember the type of suffix it had, and will use the same type again when it is serialized.
    
    Before serializing, Quantity will be put in "canonical form". This means that Exponent/suffix will be adjusted up or down (with a corresponding increase or decrease in Mantissa) such that:
      a. No precision is lost
      b. No fractional digits will be emitted
      c. The exponent (or suffix) is as large as possible.
    The sign will be omitted unless the number is negative.
    
    Examples:
      1.5 will be serialized as "1500m"
      1.5Gi will be serialized as "1536Mi"
    
    Note that the quantity will NEVER be internally represented by a floating point number. That is the whole point of this exercise.
    
    Non-canonical values will still parse as long as they are well formed, but will be re-emitted in their canonical form. (So always use canonical form, or don't diff.)
    
    This format is intended to make it difficult to use these numbers without writing some sort of special handling code in the hopes that that will cause implementors to also use a fixed point implementation.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].downwardAPI.items.[N].resourceFieldRef.resource
    string    Required: resource to select
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].emptyDir.medium
    string    What type of storage medium should back this directory. The default is "" which means to use the node's default medium. Must be an empty string (default) or Memory. More info: https://kubernetes.io/docs/concepts/storage/volumes#emptydir
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].emptyDir.sizeLimit
    string    Quantity is a fixed-point representation of a number. It provides convenient marshaling/unmarshaling in JSON and YAML, in addition to String() and AsInt64() accessors.
    
    The serialization format is:
    
    <quantity>        ::= <signedNumber><suffix>
      (Note that <suffix> may be empty, from the "" case in <decimalSI>.)
    <digit>           ::= 0 | 1 | ... | 9 <digits>          ::= <digit> | <digit><digits> <number>          ::= <digits> | <digits>.<digits> | <digits>. | .<digits> <sign>            ::= "+" | "-" <signedNumber>    ::= <number> | <sign><number> <suffix>          ::= <binarySI> | <decimalExponent> | <decimalSI> <binarySI>        ::= Ki | Mi | Gi | Ti | Pi | Ei
      (International System of units; See: http://physics.nist.gov/cuu/Units/binary.html)
    <decimalSI>       ::= m | "" | k | M | G | T | P | E
      (Note that 1024 = 1Ki but 1000 = 1k; I didn't choose the capitalization.)
    <decimalExponent> ::= "e" <signedNumber> | "E" <signedNumber>
    
    No matter which of the three exponent forms is used, no quantity may represent a number greater than 2^63-1 in magnitude, nor may it have more than 3 decimal places. Numbers larger or more precise will be capped or rounded up. (E.g.: 0.1m will rounded up to 1m.) This may be extended in the future if we require larger or smaller quantities.
    
    When a Quantity is parsed from a string, it will remember the type of suffix it had, and will use the same type again when it is serialized.
    
    Before serializing, Quantity will be put in "canonical form". This means that Exponent/suffix will be adjusted up or down (with a corresponding increase or decrease in Mantissa) such that:
      a. No precision is lost
      b. No fractional digits will be emitted
      c. The exponent (or suffix) is as large as possible.
    The sign will be omitted unless the number is negative.
    
    Examples:
      1.5 will be serialized as "1500m"
      1.5Gi will be serialized as "1536Mi"
    
    Note that the quantity will NEVER be internally represented by a floating point number. That is the whole point of this exercise.
    
    Non-canonical values will still parse as long as they are well formed, but will be re-emitted in their canonical form. (So always use canonical form, or don't diff.)
    
    This format is intended to make it difficult to use these numbers without writing some sort of special handling code in the hopes that that will cause implementors to also use a fixed point implementation.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].ephemeral.readOnly
    boolean    Specifies a read-only configuration for the volume. Defaults to false (read/write).
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].ephemeral.volumeClaimTemplate.metadata.annotations.{*}
    string    Annotations is an unstructured key value map stored with a resource that may be set by external tools to store and retrieve arbitrary metadata. They are not queryable and should be preserved when modifying objects. More info: http://kubernetes.io/docs/user-guide/annotations
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].ephemeral.volumeClaimTemplate.metadata.clusterName
    string    The name of the cluster which the object belongs to. This is used to distinguish resources with same name and namespace in different clusters. This field is not set anywhere right now and apiserver is going to ignore it if set in create or update request.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].ephemeral.volumeClaimTemplate.metadata.creationTimestamp
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].ephemeral.volumeClaimTemplate.metadata.deletionGracePeriodSeconds
    integer    Number of seconds allowed for this object to gracefully terminate before it will be removed from the system. Only set when deletionTimestamp is also set. May only be shortened. Read-only.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].ephemeral.volumeClaimTemplate.metadata.deletionTimestamp
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].ephemeral.volumeClaimTemplate.metadata.finalizers.[N]
    array<string>    Must be empty before the object is deleted from the registry. Each entry is an identifier for the responsible component that will remove the entry from the list. If the deletionTimestamp of the object is non-nil, entries in this list can only be removed. Finalizers may be processed and removed in any order.  Order is NOT enforced because it introduces significant risk of stuck finalizers. finalizers is a shared field, any actor with permission can reorder it. If the finalizer list is processed in order, then this can lead to a situation in which the component responsible for the first finalizer in the list is waiting for a signal (field value, external system, or other) produced by a component responsible for a finalizer later in the list, resulting in a deadlock. Without enforced ordering finalizers are free to order amongst themselves and are not vulnerable to ordering changes in the list.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].ephemeral.volumeClaimTemplate.metadata.generateName
    string    GenerateName is an optional prefix, used by the server, to generate a unique name ONLY IF the Name field has not been provided. If this field is used, the name returned to the client will be different than the name passed. This value will also be combined with a unique suffix. The provided value has the same validation rules as the Name field, and may be truncated by the length of the suffix required to make the value unique on the server.
    
    If this field is specified and the generated name exists, the server will NOT return a 409 - instead, it will either return 201 Created or 500 with Reason ServerTimeout indicating a unique name could not be found in the time allotted, and the client should retry (optionally after the time indicated in the Retry-After header).
    
    Applied only if Name is not specified. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#idempotency
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].ephemeral.volumeClaimTemplate.metadata.generation
    integer    A sequence number representing a specific generation of the desired state. Populated by the system. Read-only.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].ephemeral.volumeClaimTemplate.metadata.labels.{*}
    string    Map of string keys and values that can be used to organize and categorize (scope and select) objects. May match selectors of replication controllers and services. More info: http://kubernetes.io/docs/user-guide/labels
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].ephemeral.volumeClaimTemplate.metadata.managedFields.[N].apiVersion
    string    APIVersion defines the version of this resource that this field set applies to. The format is "group/version" just like the top-level APIVersion field. It is necessary to track the version of a field set because it cannot be automatically converted.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].ephemeral.volumeClaimTemplate.metadata.managedFields.[N].fieldsType
    string    FieldsType is the discriminator for the different fields format and version. There is currently only one possible value: "FieldsV1"
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].ephemeral.volumeClaimTemplate.metadata.managedFields.[N].fieldsV1
    object    FieldsV1 stores a set of fields in a data structure like a Trie, in JSON format.
    
    Each key is either a '.' representing the field itself, and will always map to an empty set, or a string representing a sub-field or item. The string will follow one of these four formats: 'f:<name>', where <name> is the name of a field in a struct, or key in a map 'v:<value>', where <value> is the exact json formatted value of a list item 'i:<index>', where <index> is position of a item in a list 'k:<keys>', where <keys> is a map of  a list item's key fields to their unique values If a key maps to an empty Fields value, the field that key represents is part of the set.
    
    The exact format is defined in sigs.k8s.io/structured-merge-diff
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].ephemeral.volumeClaimTemplate.metadata.managedFields.[N].manager
    string    Manager is an identifier of the workflow managing these fields.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].ephemeral.volumeClaimTemplate.metadata.managedFields.[N].operation
    string    Operation is the type of operation which lead to this ManagedFieldsEntry being created. The only valid values for this field are 'Apply' and 'Update'.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].ephemeral.volumeClaimTemplate.metadata.managedFields.[N].time
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].ephemeral.volumeClaimTemplate.metadata.name
    string    Name must be unique within a namespace. Is required when creating resources, although some resources may allow a client to request the generation of an appropriate name automatically. Name is primarily intended for creation idempotence and configuration definition. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/identifiers#names
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].ephemeral.volumeClaimTemplate.metadata.namespace
    string    Namespace defines the space within which each name must be unique. An empty namespace is equivalent to the "default" namespace, but "default" is the canonical representation. Not all objects are required to be scoped to a namespace - the value of this field for those objects will be empty.
    
    Must be a DNS_LABEL. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/namespaces
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].ephemeral.volumeClaimTemplate.metadata.ownerReferences.[N].apiVersion
    string    API version of the referent.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].ephemeral.volumeClaimTemplate.metadata.ownerReferences.[N].blockOwnerDeletion
    boolean    If true, AND if the owner has the "foregroundDeletion" finalizer, then the owner cannot be deleted from the key-value store until this reference is removed. Defaults to false. To set this field, a user needs "delete" permission of the owner, otherwise 422 (Unprocessable Entity) will be returned.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].ephemeral.volumeClaimTemplate.metadata.ownerReferences.[N].controller
    boolean    If true, this reference points to the managing controller.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].ephemeral.volumeClaimTemplate.metadata.ownerReferences.[N].kind
    string    Kind of the referent. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].ephemeral.volumeClaimTemplate.metadata.ownerReferences.[N].name
    string    Name of the referent. More info: http://kubernetes.io/docs/user-guide/identifiers#names
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].ephemeral.volumeClaimTemplate.metadata.ownerReferences.[N].uid
    string    UID of the referent. More info: http://kubernetes.io/docs/user-guide/identifiers#uids
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].ephemeral.volumeClaimTemplate.metadata.resourceVersion
    string    An opaque value that represents the internal version of this object that can be used by clients to determine when objects have changed. May be used for optimistic concurrency, change detection, and the watch operation on a resource or set of resources. Clients must treat these values as opaque and passed unmodified back to the server. They may only be valid for a particular resource or set of resources.
    
    Populated by the system. Read-only. Value must be treated as opaque by clients and . More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#concurrency-control-and-consistency
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].ephemeral.volumeClaimTemplate.metadata.selfLink
    string    SelfLink is a URL representing this object. Populated by the system. Read-only.
    
    DEPRECATED Kubernetes will stop propagating this field in 1.20 release and the field is planned to be removed in 1.21 release.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].ephemeral.volumeClaimTemplate.metadata.uid
    string    UID is the unique in time and space value for this object. It is typically generated by the server on successful creation of a resource and is not allowed to change on PUT operations.
    
    Populated by the system. Read-only. More info: http://kubernetes.io/docs/user-guide/identifiers#uids
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].ephemeral.volumeClaimTemplate.spec.accessModes.[N]
    array<string>    AccessModes contains the desired access modes the volume should have. More info: https://kubernetes.io/docs/concepts/storage/persistent-volumes#access-modes-1
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].ephemeral.volumeClaimTemplate.spec.dataSource.apiGroup
    string    APIGroup is the group for the resource being referenced. If APIGroup is not specified, the specified Kind must be in the core API group. For any other third-party types, APIGroup is required.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].ephemeral.volumeClaimTemplate.spec.dataSource.kind
    string    Kind is the type of resource being referenced
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].ephemeral.volumeClaimTemplate.spec.dataSource.name
    string    Name is the name of resource being referenced
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].ephemeral.volumeClaimTemplate.spec.resources.limits.{*}
    string    Limits describes the maximum amount of compute resources allowed. More info: https://kubernetes.io/docs/concepts/configuration/manage-compute-resources-container/
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].ephemeral.volumeClaimTemplate.spec.resources.requests.{*}
    string    Requests describes the minimum amount of compute resources required. If Requests is omitted for a container, it defaults to Limits if that is explicitly specified, otherwise to an implementation-defined value. More info: https://kubernetes.io/docs/concepts/configuration/manage-compute-resources-container/
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].ephemeral.volumeClaimTemplate.spec.selector.matchExpressions.[N].key
    string    key is the label key that the selector applies to.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].ephemeral.volumeClaimTemplate.spec.selector.matchExpressions.[N].operator
    string    operator represents a key's relationship to a set of values. Valid operators are In, NotIn, Exists and DoesNotExist.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].ephemeral.volumeClaimTemplate.spec.selector.matchExpressions.[N].values.[N]
    array<string>    values is an array of string values. If the operator is In or NotIn, the values array must be non-empty. If the operator is Exists or DoesNotExist, the values array must be empty. This array is replaced during a strategic merge patch.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].ephemeral.volumeClaimTemplate.spec.selector.matchLabels.{*}
    string    matchLabels is a map of {key,value} pairs. A single {key,value} in the matchLabels map is equivalent to an element of matchExpressions, whose key field is "key", the operator is "In", and the values array contains only "value". The requirements are ANDed.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].ephemeral.volumeClaimTemplate.spec.storageClassName
    string    Name of the StorageClass required by the claim. More info: https://kubernetes.io/docs/concepts/storage/persistent-volumes#class-1
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].ephemeral.volumeClaimTemplate.spec.volumeMode
    string    volumeMode defines what type of volume is required by the claim. Value of Filesystem is implied when not included in claim spec.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].ephemeral.volumeClaimTemplate.spec.volumeName
    string    VolumeName is the binding reference to the PersistentVolume backing this claim.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].fc.fsType
    string    Filesystem type to mount. Must be a filesystem type supported by the host operating system. Ex. "ext4", "xfs", "ntfs". Implicitly inferred to be "ext4" if unspecified.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].fc.lun
    integer    Optional: FC target lun number
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].fc.readOnly
    boolean    Optional: Defaults to false (read/write). ReadOnly here will force the ReadOnly setting in VolumeMounts.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].fc.targetWWNs.[N]
    array<string>    Optional: FC target worldwide names (WWNs)
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].fc.wwids.[N]
    array<string>    Optional: FC volume world wide identifiers (wwids) Either wwids or combination of targetWWNs and lun must be set, but not both simultaneously.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].flexVolume.driver
    string    Driver is the name of the driver to use for this volume.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].flexVolume.fsType
    string    Filesystem type to mount. Must be a filesystem type supported by the host operating system. Ex. "ext4", "xfs", "ntfs". The default filesystem depends on FlexVolume script.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].flexVolume.options.{*}
    string    Optional: Extra command options if any.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].flexVolume.readOnly
    boolean    Optional: Defaults to false (read/write). ReadOnly here will force the ReadOnly setting in VolumeMounts.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].flexVolume.secretRef.name
    string    Name of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].flocker.datasetName
    string    Name of the dataset stored as metadata -> name on the dataset for Flocker should be considered as deprecated
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].flocker.datasetUUID
    string    UUID of the dataset. This is unique identifier of a Flocker dataset
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].gcePersistentDisk.fsType
    string    Filesystem type of the volume that you want to mount. Tip: Ensure that the filesystem type is supported by the host operating system. Examples: "ext4", "xfs", "ntfs". Implicitly inferred to be "ext4" if unspecified. More info: https://kubernetes.io/docs/concepts/storage/volumes#gcepersistentdisk
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].gcePersistentDisk.partition
    integer    The partition in the volume that you want to mount. If omitted, the default is to mount by volume name. Examples: For volume /dev/sda1, you specify the partition as "1". Similarly, the volume partition for /dev/sda is "0" (or you can leave the property empty). More info: https://kubernetes.io/docs/concepts/storage/volumes#gcepersistentdisk
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].gcePersistentDisk.pdName
    string    Unique name of the PD resource in GCE. Used to identify the disk in GCE. More info: https://kubernetes.io/docs/concepts/storage/volumes#gcepersistentdisk
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].gcePersistentDisk.readOnly
    boolean    ReadOnly here will force the ReadOnly setting in VolumeMounts. Defaults to false. More info: https://kubernetes.io/docs/concepts/storage/volumes#gcepersistentdisk
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].gitRepo.directory
    string    Target directory name. Must not contain or start with '..'.  If '.' is supplied, the volume directory will be the git repository.  Otherwise, if specified, the volume will contain the git repository in the subdirectory with the given name.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].gitRepo.repository
    string    Repository URL
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].gitRepo.revision
    string    Commit hash for the specified revision.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].glusterfs.endpoints
    string    EndpointsName is the endpoint name that details Glusterfs topology. More info: https://examples.k8s.io/volumes/glusterfs/README.md#create-a-pod
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].glusterfs.path
    string    Path is the Glusterfs volume path. More info: https://examples.k8s.io/volumes/glusterfs/README.md#create-a-pod
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].glusterfs.readOnly
    boolean    ReadOnly here will force the Glusterfs volume to be mounted with read-only permissions. Defaults to false. More info: https://examples.k8s.io/volumes/glusterfs/README.md#create-a-pod
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].hostPath.path
    string    Path of the directory on the host. If the path is a symlink, it will follow the link to the real path. More info: https://kubernetes.io/docs/concepts/storage/volumes#hostpath
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].hostPath.type
    string    Type for HostPath Volume Defaults to "" More info: https://kubernetes.io/docs/concepts/storage/volumes#hostpath
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].iscsi.chapAuthDiscovery
    boolean    whether support iSCSI Discovery CHAP authentication
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].iscsi.chapAuthSession
    boolean    whether support iSCSI Session CHAP authentication
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].iscsi.fsType
    string    Filesystem type of the volume that you want to mount. Tip: Ensure that the filesystem type is supported by the host operating system. Examples: "ext4", "xfs", "ntfs". Implicitly inferred to be "ext4" if unspecified. More info: https://kubernetes.io/docs/concepts/storage/volumes#iscsi
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].iscsi.initiatorName
    string    Custom iSCSI Initiator Name. If initiatorName is specified with iscsiInterface simultaneously, new iSCSI interface <target portal>:<volume name> will be created for the connection.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].iscsi.iqn
    string    Target iSCSI Qualified Name.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].iscsi.iscsiInterface
    string    iSCSI Interface Name that uses an iSCSI transport. Defaults to 'default' (tcp).
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].iscsi.lun
    integer    iSCSI Target Lun number.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].iscsi.portals.[N]
    array<string>    iSCSI Target Portal List. The portal is either an IP or ip_addr:port if the port is other than default (typically TCP ports 860 and 3260).
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].iscsi.readOnly
    boolean    ReadOnly here will force the ReadOnly setting in VolumeMounts. Defaults to false.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].iscsi.secretRef.name
    string    Name of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].iscsi.targetPortal
    string    iSCSI Target Portal. The Portal is either an IP or ip_addr:port if the port is other than default (typically TCP ports 860 and 3260).
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].localDir.sizeLimit
    string    Quantity is a fixed-point representation of a number. It provides convenient marshaling/unmarshaling in JSON and YAML, in addition to String() and AsInt64() accessors.
    
    The serialization format is:
    
    <quantity>        ::= <signedNumber><suffix>
      (Note that <suffix> may be empty, from the "" case in <decimalSI>.)
    <digit>           ::= 0 | 1 | ... | 9 <digits>          ::= <digit> | <digit><digits> <number>          ::= <digits> | <digits>.<digits> | <digits>. | .<digits> <sign>            ::= "+" | "-" <signedNumber>    ::= <number> | <sign><number> <suffix>          ::= <binarySI> | <decimalExponent> | <decimalSI> <binarySI>        ::= Ki | Mi | Gi | Ti | Pi | Ei
      (International System of units; See: http://physics.nist.gov/cuu/Units/binary.html)
    <decimalSI>       ::= m | "" | k | M | G | T | P | E
      (Note that 1024 = 1Ki but 1000 = 1k; I didn't choose the capitalization.)
    <decimalExponent> ::= "e" <signedNumber> | "E" <signedNumber>
    
    No matter which of the three exponent forms is used, no quantity may represent a number greater than 2^63-1 in magnitude, nor may it have more than 3 decimal places. Numbers larger or more precise will be capped or rounded up. (E.g.: 0.1m will rounded up to 1m.) This may be extended in the future if we require larger or smaller quantities.
    
    When a Quantity is parsed from a string, it will remember the type of suffix it had, and will use the same type again when it is serialized.
    
    Before serializing, Quantity will be put in "canonical form". This means that Exponent/suffix will be adjusted up or down (with a corresponding increase or decrease in Mantissa) such that:
      a. No precision is lost
      b. No fractional digits will be emitted
      c. The exponent (or suffix) is as large as possible.
    The sign will be omitted unless the number is negative.
    
    Examples:
      1.5 will be serialized as "1500m"
      1.5Gi will be serialized as "1536Mi"
    
    Note that the quantity will NEVER be internally represented by a floating point number. That is the whole point of this exercise.
    
    Non-canonical values will still parse as long as they are well formed, but will be re-emitted in their canonical form. (So always use canonical form, or don't diff.)
    
    This format is intended to make it difficult to use these numbers without writing some sort of special handling code in the hopes that that will cause implementors to also use a fixed point implementation.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].name
    string    Volume's name. Must be a DNS_LABEL and unique within the pod. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].nfs.path
    string    Path that is exported by the NFS server. More info: https://kubernetes.io/docs/concepts/storage/volumes#nfs
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].nfs.readOnly
    boolean    ReadOnly here will force the NFS export to be mounted with read-only permissions. Defaults to false. More info: https://kubernetes.io/docs/concepts/storage/volumes#nfs
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].nfs.server
    string    Server is the hostname or IP address of the NFS server. More info: https://kubernetes.io/docs/concepts/storage/volumes#nfs
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].persistentVolumeClaim.claimName
    string    ClaimName is the name of a PersistentVolumeClaim in the same namespace as the pod using this volume. More info: https://kubernetes.io/docs/concepts/storage/persistent-volumes#persistentvolumeclaims
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].persistentVolumeClaim.readOnly
    boolean    Will force the ReadOnly setting in VolumeMounts. Default false.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].photonPersistentDisk.fsType
    string    Filesystem type to mount. Must be a filesystem type supported by the host operating system. Ex. "ext4", "xfs", "ntfs". Implicitly inferred to be "ext4" if unspecified.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].photonPersistentDisk.pdID
    string    ID that identifies Photon Controller persistent disk
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].portworxVolume.fsType
    string    FSType represents the filesystem type to mount Must be a filesystem type supported by the host operating system. Ex. "ext4", "xfs". Implicitly inferred to be "ext4" if unspecified.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].portworxVolume.readOnly
    boolean    Defaults to false (read/write). ReadOnly here will force the ReadOnly setting in VolumeMounts.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].portworxVolume.volumeID
    string    VolumeID uniquely identifies a Portworx volume
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].projected.defaultMode
    integer    Mode bits used to set permissions on created files by default. Must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. Directories within the path are not affected by this setting. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].projected.sources.[N].configMap.items.[N].key
    string    The key to project.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].projected.sources.[N].configMap.items.[N].mode
    integer    Optional: mode bits used to set permissions on this file. Must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. If not specified, the volume defaultMode will be used. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].projected.sources.[N].configMap.items.[N].path
    string    The relative path of the file to map the key to. May not be an absolute path. May not contain the path element '..'. May not start with the string '..'.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].projected.sources.[N].configMap.name
    string    Name of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].projected.sources.[N].configMap.optional
    boolean    Specify whether the ConfigMap or its keys must be defined
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].projected.sources.[N].downwardAPI.items.[N].fieldRef.apiVersion
    string    Version of the schema the FieldPath is written in terms of, defaults to "v1".
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].projected.sources.[N].downwardAPI.items.[N].fieldRef.fieldPath
    string    Path of the field to select in the specified API version.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].projected.sources.[N].downwardAPI.items.[N].mode
    integer    Optional: mode bits used to set permissions on this file, must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. If not specified, the volume defaultMode will be used. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].projected.sources.[N].downwardAPI.items.[N].path
    string    Required: Path is  the relative path name of the file to be created. Must not be absolute or contain the '..' path. Must be utf-8 encoded. The first item of the relative path must not start with '..'
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].projected.sources.[N].downwardAPI.items.[N].resourceFieldRef.containerName
    string    Container name: required for volumes, optional for env vars
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].projected.sources.[N].downwardAPI.items.[N].resourceFieldRef.divisor
    string    Quantity is a fixed-point representation of a number. It provides convenient marshaling/unmarshaling in JSON and YAML, in addition to String() and AsInt64() accessors.
    
    The serialization format is:
    
    <quantity>        ::= <signedNumber><suffix>
      (Note that <suffix> may be empty, from the "" case in <decimalSI>.)
    <digit>           ::= 0 | 1 | ... | 9 <digits>          ::= <digit> | <digit><digits> <number>          ::= <digits> | <digits>.<digits> | <digits>. | .<digits> <sign>            ::= "+" | "-" <signedNumber>    ::= <number> | <sign><number> <suffix>          ::= <binarySI> | <decimalExponent> | <decimalSI> <binarySI>        ::= Ki | Mi | Gi | Ti | Pi | Ei
      (International System of units; See: http://physics.nist.gov/cuu/Units/binary.html)
    <decimalSI>       ::= m | "" | k | M | G | T | P | E
      (Note that 1024 = 1Ki but 1000 = 1k; I didn't choose the capitalization.)
    <decimalExponent> ::= "e" <signedNumber> | "E" <signedNumber>
    
    No matter which of the three exponent forms is used, no quantity may represent a number greater than 2^63-1 in magnitude, nor may it have more than 3 decimal places. Numbers larger or more precise will be capped or rounded up. (E.g.: 0.1m will rounded up to 1m.) This may be extended in the future if we require larger or smaller quantities.
    
    When a Quantity is parsed from a string, it will remember the type of suffix it had, and will use the same type again when it is serialized.
    
    Before serializing, Quantity will be put in "canonical form". This means that Exponent/suffix will be adjusted up or down (with a corresponding increase or decrease in Mantissa) such that:
      a. No precision is lost
      b. No fractional digits will be emitted
      c. The exponent (or suffix) is as large as possible.
    The sign will be omitted unless the number is negative.
    
    Examples:
      1.5 will be serialized as "1500m"
      1.5Gi will be serialized as "1536Mi"
    
    Note that the quantity will NEVER be internally represented by a floating point number. That is the whole point of this exercise.
    
    Non-canonical values will still parse as long as they are well formed, but will be re-emitted in their canonical form. (So always use canonical form, or don't diff.)
    
    This format is intended to make it difficult to use these numbers without writing some sort of special handling code in the hopes that that will cause implementors to also use a fixed point implementation.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].projected.sources.[N].downwardAPI.items.[N].resourceFieldRef.resource
    string    Required: resource to select
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].projected.sources.[N].secret.items.[N].key
    string    The key to project.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].projected.sources.[N].secret.items.[N].mode
    integer    Optional: mode bits used to set permissions on this file. Must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. If not specified, the volume defaultMode will be used. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].projected.sources.[N].secret.items.[N].path
    string    The relative path of the file to map the key to. May not be an absolute path. May not contain the path element '..'. May not start with the string '..'.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].projected.sources.[N].secret.name
    string    Name of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].projected.sources.[N].secret.optional
    boolean    Specify whether the Secret or its key must be defined
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].projected.sources.[N].serviceAccountToken.audience
    string    Audience is the intended audience of the token. A recipient of a token must identify itself with an identifier specified in the audience of the token, and otherwise should reject the token. The audience defaults to the identifier of the apiserver.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].projected.sources.[N].serviceAccountToken.expirationSeconds
    integer    ExpirationSeconds is the requested duration of validity of the service account token. As the token approaches expiration, the kubelet volume plugin will proactively rotate the service account token. The kubelet will start trying to rotate the token if the token is older than 80 percent of its time to live or if the token is older than 24 hours.Defaults to 1 hour and must be at least 10 minutes.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].projected.sources.[N].serviceAccountToken.path
    string    Path is the path relative to the mount point of the file to project the token into.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].quobyte.group
    string    Group to map volume access to Default is no group
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].quobyte.readOnly
    boolean    ReadOnly here will force the Quobyte volume to be mounted with read-only permissions. Defaults to false.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].quobyte.registry
    string    Registry represents a single or multiple Quobyte Registry services specified as a string as host:port pair (multiple entries are separated with commas) which acts as the central registry for volumes
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].quobyte.tenant
    string    Tenant owning the given Quobyte volume in the Backend Used with dynamically provisioned Quobyte volumes, value is set by the plugin
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].quobyte.user
    string    User to map volume access to Defaults to serivceaccount user
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].quobyte.volume
    string    Volume is a string that references an already created Quobyte volume by name.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].rbd.fsType
    string    Filesystem type of the volume that you want to mount. Tip: Ensure that the filesystem type is supported by the host operating system. Examples: "ext4", "xfs", "ntfs". Implicitly inferred to be "ext4" if unspecified. More info: https://kubernetes.io/docs/concepts/storage/volumes#rbd
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].rbd.image
    string    The rados image name. More info: https://examples.k8s.io/volumes/rbd/README.md#how-to-use-it
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].rbd.keyring
    string    Keyring is the path to key ring for RBDUser. Default is /etc/ceph/keyring. More info: https://examples.k8s.io/volumes/rbd/README.md#how-to-use-it
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].rbd.monitors.[N]
    array<string>    A collection of Ceph monitors. More info: https://examples.k8s.io/volumes/rbd/README.md#how-to-use-it
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].rbd.pool
    string    The rados pool name. Default is rbd. More info: https://examples.k8s.io/volumes/rbd/README.md#how-to-use-it
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].rbd.readOnly
    boolean    ReadOnly here will force the ReadOnly setting in VolumeMounts. Defaults to false. More info: https://examples.k8s.io/volumes/rbd/README.md#how-to-use-it
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].rbd.secretRef.name
    string    Name of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].rbd.user
    string    The rados user name. Default is admin. More info: https://examples.k8s.io/volumes/rbd/README.md#how-to-use-it
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].scaleIO.fsType
    string    Filesystem type to mount. Must be a filesystem type supported by the host operating system. Ex. "ext4", "xfs", "ntfs". Default is "xfs".
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].scaleIO.gateway
    string    The host address of the ScaleIO API Gateway.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].scaleIO.protectionDomain
    string    The name of the ScaleIO Protection Domain for the configured storage.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].scaleIO.readOnly
    boolean    Defaults to false (read/write). ReadOnly here will force the ReadOnly setting in VolumeMounts.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].scaleIO.secretRef.name
    string    Name of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].scaleIO.sslEnabled
    boolean    Flag to enable/disable SSL communication with Gateway, default false
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].scaleIO.storageMode
    string    Indicates whether the storage for a volume should be ThickProvisioned or ThinProvisioned. Default is ThinProvisioned.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].scaleIO.storagePool
    string    The ScaleIO Storage Pool associated with the protection domain.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].scaleIO.system
    string    The name of the storage system as configured in ScaleIO.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].scaleIO.volumeName
    string    The name of a volume already created in the ScaleIO system that is associated with this volume source.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].secret.defaultMode
    integer    Optional: mode bits used to set permissions on created files by default. Must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. Defaults to 0644. Directories within the path are not affected by this setting. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].secret.items.[N].key
    string    The key to project.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].secret.items.[N].mode
    integer    Optional: mode bits used to set permissions on this file. Must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. If not specified, the volume defaultMode will be used. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].secret.items.[N].path
    string    The relative path of the file to map the key to. May not be an absolute path. May not contain the path element '..'. May not start with the string '..'.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].secret.optional
    boolean    Specify whether the Secret or its keys must be defined
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].secret.secretName
    string    Name of the secret in the pod's namespace to use. More info: https://kubernetes.io/docs/concepts/storage/volumes#secret
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].storageos.fsType
    string    Filesystem type to mount. Must be a filesystem type supported by the host operating system. Ex. "ext4", "xfs", "ntfs". Implicitly inferred to be "ext4" if unspecified.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].storageos.readOnly
    boolean    Defaults to false (read/write). ReadOnly here will force the ReadOnly setting in VolumeMounts.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].storageos.secretRef.name
    string    Name of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].storageos.volumeName
    string    VolumeName is the human-readable name of the StorageOS volume.  Volume names are only unique within a namespace.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].storageos.volumeNamespace
    string    VolumeNamespace specifies the scope of the volume within StorageOS.  If no namespace is specified then the Pod's namespace will be used.  This allows the Kubernetes name scoping to be mirrored within StorageOS for tighter integration. Set VolumeName to any name to override the default behaviour. Set to "default" if you are not using namespaces within StorageOS. Namespaces that do not pre-exist within StorageOS will be created.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].vsphereVolume.fsType
    string    Filesystem type to mount. Must be a filesystem type supported by the host operating system. Ex. "ext4", "xfs", "ntfs". Implicitly inferred to be "ext4" if unspecified.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].vsphereVolume.storagePolicyID
    string    Storage Policy Based Management (SPBM) profile ID associated with the StoragePolicyName.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].vsphereVolume.storagePolicyName
    string    Storage Policy Based Management (SPBM) profile name.
  items.[N].spec.jobTemplate.spec.template.spec.volumes.[N].vsphereVolume.volumePath
    string    Path that identifies vSphere volume vmdk
  items.[N].spec.jobTemplate.spec.ttlSecondsAfterFinished
    integer    ttlSecondsAfterFinished limits the lifetime of a Job that has finished execution (either Complete or Failed). If this field is set, ttlSecondsAfterFinished after the Job finishes, it is eligible to be automatically deleted. When the Job is being deleted, its lifecycle guarantees (e.g. finalizers) will be honored. If this field is unset, the Job won't be automatically deleted. If this field is set to zero, the Job becomes eligible to be deleted immediately after it finishes. This field is alpha-level and is only honored by servers that enable the TTLAfterFinished feature.
  items.[N].spec.schedule
    string    The schedule in Cron format, see https://en.wikipedia.org/wiki/Cron.
  items.[N].spec.startingDeadlineSeconds
    integer    Optional deadline in seconds for starting the job if it misses scheduled time for any reason.  Missed jobs executions will be counted as failed ones.
  items.[N].spec.successfulJobsHistoryLimit
    integer    The number of successful finished jobs to retain. This is a pointer to distinguish between explicit zero and not specified. Defaults to 3.
  items.[N].spec.suspend
    boolean    This flag tells the controller to suspend subsequent executions, it does not apply to already started executions.  Defaults to false.
  items.[N].status.active.[N].apiVersion
    string    API version of the referent.
  items.[N].status.active.[N].fieldPath
    string    If referring to a piece of an object instead of an entire object, this string should contain a valid JSON/Go field access statement, such as desiredState.manifest.containers[2]. For example, if the object reference is to a container within a pod, this would take on a value like: "spec.containers{name}" (where "name" refers to the name of the container that triggered the event) or if no container name is specified "spec.containers[2]" (container with index 2 in this pod). This syntax is chosen only to have some well-defined way of referencing a part of an object.
  items.[N].status.active.[N].kind
    string    Kind of the referent. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  items.[N].status.active.[N].name
    string    Name of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  items.[N].status.active.[N].namespace
    string    Namespace of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/namespaces/
  items.[N].status.active.[N].resourceVersion
    string    Specific resourceVersion to which this reference is made, if any. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#concurrency-control-and-consistency
  items.[N].status.active.[N].uid
    string    UID of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#uids
  items.[N].status.lastScheduleTime
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  kind
    string    Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  metadata.continue
    string    continue may be set if the user set a limit on the number of items returned, and indicates that the server has more data available. The value is opaque and may be used to issue another request to the endpoint that served this list to retrieve the next set of available objects. Continuing a consistent list may not be possible if the server configuration has changed or more than a few minutes have passed. The resourceVersion field returned when using this continue value will be identical to the value in the first response, unless you have received this token from an error message.
  metadata.remainingItemCount
    integer    remainingItemCount is the number of subsequent items in the list which are not included in this list response. If the list request contained label or field selectors, then the number of remaining items is unknown and the field will be left unset and omitted during serialization. If the list is complete (either because it is not chunking or because this is the last chunk), then there are no more remaining items and this field will be left unset and omitted during serialization. Servers older than v1.15 do not set this field. The intended use of the remainingItemCount is *estimating* the size of a collection. Clients should not rely on the remainingItemCount to be set or to be exact.
  metadata.resourceVersion
    string    String that identifies the server's internal version of this object that can be used by clients to determine when objects have changed. Value must be treated as opaque by clients and passed unmodified back to the server. Populated by the system. Read-only. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#concurrency-control-and-consistency
  metadata.selfLink
    string    selfLink is a URL representing this object. Populated by the system. Read-only.
    
    DEPRECATED Kubernetes will stop propagating this field in 1.20 release and the field is planned to be removed in 1.21 release.
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apiVersion": "batch/v1beta1",
  "items": [
    {
      "metadata": {
        "annotations": {
          "description": ""
        },
        "creationTimestamp": "2022-09-06T08:56:37Z",
        "name": "cronjob-test",
        "namespace": "namespace-test",
        "resourceVersion": "615089077",
        "selfLink": "/apis/batch/v1beta1/namespaces/namespace-test/cronjobs/cronjob-test",
        "uid": "808543b6-696f-49ef-a8c9-30ab6b66c979"
      },
      "spec": {
        "concurrencyPolicy": "Forbid",
        "failedJobsHistoryLimit": 1,
        "jobTemplate": {
          "metadata": {
            "creationTimestamp": null
          },
          "spec": {
            "template": {
              "metadata": {
                "annotations": {
                  "cri.cci.io/container-type": "secure-container",
                  "log.stdoutcollection.kubernetes.io": "{\\\\\"collectionContainers\\\\\": [\\\\\"container-0\\\\\"]}"
                },
                "creationTimestamp": null
              },
              "spec": {
                "containers": [
                  {
                    "image": "redis",
                    "imagePullPolicy": "IfNotPresent",
                    "lifecycle": {},
                    "name": "container-0",
                    "resources": {
                      "limits": {
                        "cpu": "500m",
                        "memory": "1Gi"
                      },
                      "requests": {
                        "cpu": "500m",
                        "memory": "1Gi"
                      }
                    },
                    "terminationMessagePath": "/dev/termination-log",
                    "terminationMessagePolicy": "File"
                  }
                ],
                "dnsPolicy": "ClusterFirst",
                "imagePullSecrets": [
                  {
                    "name": "imagepull-secret"
                  }
                ],
                "restartPolicy": "Never",
                "schedulerName": "default-scheduler",
                "securityContext": {},
                "terminationGracePeriodSeconds": 30
              }
            }
          }
        },
        "schedule": "0 */1 * * *",
        "successfulJobsHistoryLimit": 3,
        "suspend": false
      },
      "status": {}
    }
  ],
  "kind": "CronJobList",
  "metadata": {
    "resourceVersion": "41656236",
    "selfLink": ""
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
