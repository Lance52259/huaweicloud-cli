# replaceBatchVolcanoShV1alpha1NamespacedJob

This API is used to replace a specified Volcano job.

The following fields can be updated:

- **metadata.labels**
- **metadata.generateName**
- **metadata.annotations**
- **spec.template**
- **spec.replicas**

- Service: CCI (CCI)
- API Version: v1
- Request: `PUT /apis/batch.volcano.sh/v1alpha1/namespaces/{{namespace}}/jobs/{{name}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --name
    required    string    path    name of the Job
  --namespace
    required    string    path    object name and auth scope, such as for teams and projects
  --dryRun
    optional    string    query    When present, indicates that modifications should not be persisted. An invalid or unrecognized dryRun directive will result in an error response and no further processing of the request. Valid values are: - All: all dry run stages will be processed
  --fieldManager
    optional    string    query    fieldManager is a name associated with the actor or entity thatis making these changes. The value must be less than or 128 characters long,and only contain printable characters, as defined by https://golang.org/pkg/unicode/#IsPrint.
  --pretty
    optional    string    query    If 'true', then the output is pretty printed.
  --apiVersion
    optional    string    body    APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/api-conventions.md#resources
  --kind
    optional    string    body    Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/api-conventions.md#types-kinds
  --metadata.annotations.{*}
    optional    string    body    Annotations is an unstructured key value map stored with a resource that may be set by external tools to store and retrieve arbitrary metadata. They are not queryable and should be preserved when modifying objects. More info: http://kubernetes.io/docs/user-guide/annotations
  --metadata.clusterName
    optional    string    body    The name of the cluster which the object belongs to. This isused to distinguish resources with same name and namespace in differentclusters. This field is not set anywhere right now and apiserver is goingto ignore it if set in create or update request.
  --metadata.creationTimestamp
    optional    string    body    Time is a wrapper around time.Time which supports correct marshalingto YAML and JSON. Wrappers are provided for many of the factory methods thatthe time package offers.
  --metadata.deletionGracePeriodSeconds
    optional    integer    body    Number of seconds allowed for this object to gracefully terminatebefore it will be removed from the system. Only set when deletionTimestampis also set. May only be shortened. Read-only.
  --metadata.deletionTimestamp
    optional    string    body    Time is a wrapper around time.Time which supports correct marshalingto YAML and JSON. Wrappers are provided for many of the factory methods thatthe time package offers.
  --metadata.finalizers.[N]
    optional    array<string>    body    Must be empty before the object is deleted from the registry.Each entry is an identifier for the responsible component that will removethe entry from the list. If the deletionTimestamp of the object is non-nil,entries in this list can only be removed. Finalizers may be processed andremoved in any order. Order is NOT enforced because it introduces significantrisk of stuck finalizers. finalizers is a shared field, any actor with permissioncan reorder it. If the finalizer list is processed in order, then this canlead to a situation in which the component responsible for the first finalizerin the list is waiting for a signal (field value, external system, or other)produced by a component responsible for a finalizer later in the list, resultingin a deadlock. Without enforced ordering finalizers are free to order amongstthemselves and are not vulnerable to ordering changes in the list.
  --metadata.generateName
    optional    string    body    GenerateName is an optional prefix, used by the server, to generate a unique name ONLY IF the Name field has not been provided. If this field is used, the name returned to the client will be different than the name passed. This value will also be combined with a unique suffix. The provided value has the same validation rules as the Name field, and may be truncated by the length of the suffix required to make the value unique on the server.
    
    If this field is specified and the generated name exists, the server will NOT return a 409 - instead, it will either return 201 Created or 500 with Reason ServerTimeout indicating a unique name could not be found in the time allotted, and the client should retry (optionally after the time indicated in the Retry-After header).
    
    Applied only if Name is not specified. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#idempotency
  --metadata.generation
    optional    integer    body    A sequence number representing a specific generation of the desiredstate. Populated by the system. Read-only.
  --metadata.labels.{*}
    optional    string    body    Map of string keys and values that can be used to organize and categorize (scope and select) objects. May match selectors of replication controllers and services. More info: http://kubernetes.io/docs/user-guide/labels
  --metadata.managedFields.[N].apiVersion
    optional    string    body    APIVersion defines the version of this resource that this fieldset applies to. The format is "group/version" just like the top-level APIVersionfield. It is necessary to track the version of a field set because it cannotbe automatically converted.
  --metadata.managedFields.[N].fieldsType
    optional    string    body    FieldsType is the discriminator for the different fields format and version. There is currently only one possible value: "FieldsV1"
  --metadata.managedFields.[N].fieldsV1
    optional    object    body    FieldsV1 stores a set of fields in a data structure like a Trie, in JSON format.
    
    Each key is either a '.' representing the field itself, and will always map to an empty set, or a string representing a sub-field or item. The string will follow one of these four formats: 'f:<name>', where <name> is the name of a field in a struct, or key in a map 'v:<value>', where <value> is the exact json formatted value of a list item 'i:<index>', where <index> is position of a item in a list 'k:<keys>', where <keys> is a map of  a list item's key fields to their unique values If a key maps to an empty Fields value, the field that key represents is part of the set.
    
    The exact format is defined in sigs.k8s.io/structured-merge-diff
  --metadata.managedFields.[N].manager
    optional    string    body    Manager is an identifier of the workflow managing these fields.
  --metadata.managedFields.[N].operation
    optional    string    body    Operation is the type of operation which lead to this ManagedFieldsEntrybeing created. The only valid values for this field are 'Apply' and 'Update'.
  --metadata.managedFields.[N].time
    optional    string    body    Time is a wrapper around time.Time which supports correct marshalingto YAML and JSON. Wrappers are provided for many of the factory methods thatthe time package offers.
  --metadata.name
    optional    string    body    Name must be unique within a namespace. Is required when creating resources, although some resources may allow a client to request the generation of an appropriate name automatically. Name is primarily intended for creation idempotence and configuration definition. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/identifiers#names
  --metadata.namespace
    optional    string    body    Namespace defines the space within which each name must be unique. An empty namespace is equivalent to the "default" namespace, but "default" is the canonical representation. Not all objects are required to be scoped to a namespace - the value of this field for those objects will be empty.
    
    Must be a DNS_LABEL. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/namespaces
  --metadata.ownerReferences.[N].apiVersion
    optional    string    body    API version of the referent.
  --metadata.ownerReferences.[N].blockOwnerDeletion
    optional    boolean    body    If true, AND if the owner has the "foregroundDeletion" finalizer,then the owner cannot be deleted from the key-value store until this referenceis removed. Defaults to false. To set this field, a user needs "delete"permission of the owner, otherwise 422 (Unprocessable Entity) will be returned.
  --metadata.ownerReferences.[N].controller
    optional    boolean    body    If true, this reference points to the managing controller.
  --metadata.ownerReferences.[N].kind
    optional    string    body    Kind of the referent. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  --metadata.ownerReferences.[N].name
    optional    string    body    Name of the referent. More info: http://kubernetes.io/docs/user-guide/identifiers#names
  --metadata.ownerReferences.[N].uid
    optional    string    body    UID of the referent. More info: http://kubernetes.io/docs/user-guide/identifiers#uids
  --metadata.resourceVersion
    optional    string    body    An opaque value that represents the internal version of this object that can be used by clients to determine when objects have changed. May be used for optimistic concurrency, change detection, and the watch operation on a resource or set of resources. Clients must treat these values as opaque and passed unmodified back to the server. They may only be valid for a particular resource or set of resources.
    
    Populated by the system. Read-only. Value must be treated as opaque by clients and . More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#concurrency-control-and-consistency
  --metadata.selfLink
    optional    string    body    SelfLink is a URL representing this object. Populated by the system. Read-only.
    
    DEPRECATED Kubernetes will stop propagating this field in 1.20 release and the field is planned to be removed in 1.21 release.
  --metadata.uid
    optional    string    body    UID is the unique in time and space value for this object. It is typically generated by the server on successful creation of a resource and is not allowed to change on PUT operations.
    
    Populated by the system. Read-only. More info: http://kubernetes.io/docs/user-guide/identifiers#uids
  --spec.maxRetry
    optional    integer    body    The limit for retrying submiting job, default is 3
  --spec.minAvailable
    optional    integer    body    The minimal available pods to run for this Job
  --spec.plugins
    optional    object    body    Enabled task plugins when creating job.
  --spec.policies.[N].action
    optional    string    body    The action that will be taken to the PodGroup according to Event.One of "Restart", "None". Default to None.
  --spec.policies.[N].event
    optional    string    body    The Event recorded by scheduler; the controller takes actionsaccording to this Event.
  --spec.policies.[N].timeout
    optional    object    body    Timeout is the grace period for controller to take actions. Defaultto nil (take action immediately).
  --spec.queue
    optional    string    body    The name of the queue on which job should been created
  --spec.schedulerName
    optional    string    body    SchedulerName is the default value of `tasks.template.spec.schedulerName`.
  --spec.tasks.[N].name
    optional    string    body    Name specifies the name of tasks
  --spec.tasks.[N].policies.[N].action
    optional    string    body    The action that will be taken to the PodGroup according to Event.One of "Restart", "None". Default to None.
  --spec.tasks.[N].policies.[N].event
    optional    string    body    The Event recorded by scheduler; the controller takes actionsaccording to this Event.
  --spec.tasks.[N].policies.[N].timeout
    optional    object    body    Timeout is the grace period for controller to take actions. Defaultto nil (take action immediately).
  --spec.tasks.[N].replicas
    optional    integer    body    Replicas specifies the replicas of this TaskSpec in Job
  --spec.tasks.[N].template
    optional    object    body    Specifies the pod that will be created for this TaskSpec whenexecuting a Job
  --spec.volumes.[N].mountPath
    optional    string    body    Path within the container at which the volume should be mounted.Must not contain ':'.
  --spec.volumes.[N].volumeClaim.apiVersion
    optional    string    body    APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources
  --spec.volumes.[N].volumeClaim.kind
    optional    string    body    Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  --spec.volumes.[N].volumeClaim.metadata.annotations.{*}
    optional    string    body    Annotations is an unstructured key value map stored with a resource that may be set by external tools to store and retrieve arbitrary metadata. They are not queryable and should be preserved when modifying objects. More info: http://kubernetes.io/docs/user-guide/annotations
  --spec.volumes.[N].volumeClaim.metadata.clusterName
    optional    string    body    The name of the cluster which the object belongs to. This isused to distinguish resources with same name and namespace in differentclusters. This field is not set anywhere right now and apiserver is goingto ignore it if set in create or update request.
  --spec.volumes.[N].volumeClaim.metadata.creationTimestamp
    optional    string    body    Time is a wrapper around time.Time which supports correct marshalingto YAML and JSON. Wrappers are provided for many of the factory methods thatthe time package offers.
  --spec.volumes.[N].volumeClaim.metadata.deletionGracePeriodSeconds
    optional    integer    body    Number of seconds allowed for this object to gracefully terminatebefore it will be removed from the system. Only set when deletionTimestampis also set. May only be shortened. Read-only.
  --spec.volumes.[N].volumeClaim.metadata.deletionTimestamp
    optional    string    body    Time is a wrapper around time.Time which supports correct marshalingto YAML and JSON. Wrappers are provided for many of the factory methods thatthe time package offers.
  --spec.volumes.[N].volumeClaim.metadata.finalizers.[N]
    optional    array<string>    body    Must be empty before the object is deleted from the registry.Each entry is an identifier for the responsible component that will removethe entry from the list. If the deletionTimestamp of the object is non-nil,entries in this list can only be removed. Finalizers may be processed andremoved in any order. Order is NOT enforced because it introduces significantrisk of stuck finalizers. finalizers is a shared field, any actor with permissioncan reorder it. If the finalizer list is processed in order, then this canlead to a situation in which the component responsible for the first finalizerin the list is waiting for a signal (field value, external system, or other)produced by a component responsible for a finalizer later in the list, resultingin a deadlock. Without enforced ordering finalizers are free to order amongstthemselves and are not vulnerable to ordering changes in the list.
  --spec.volumes.[N].volumeClaim.metadata.generateName
    optional    string    body    GenerateName is an optional prefix, used by the server, to generate a unique name ONLY IF the Name field has not been provided. If this field is used, the name returned to the client will be different than the name passed. This value will also be combined with a unique suffix. The provided value has the same validation rules as the Name field, and may be truncated by the length of the suffix required to make the value unique on the server.
    
    If this field is specified and the generated name exists, the server will NOT return a 409 - instead, it will either return 201 Created or 500 with Reason ServerTimeout indicating a unique name could not be found in the time allotted, and the client should retry (optionally after the time indicated in the Retry-After header).
    
    Applied only if Name is not specified. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#idempotency
  --spec.volumes.[N].volumeClaim.metadata.generation
    optional    integer    body    A sequence number representing a specific generation of the desiredstate. Populated by the system. Read-only.
  --spec.volumes.[N].volumeClaim.metadata.labels.{*}
    optional    string    body    Map of string keys and values that can be used to organize and categorize (scope and select) objects. May match selectors of replication controllers and services. More info: http://kubernetes.io/docs/user-guide/labels
  --spec.volumes.[N].volumeClaim.metadata.managedFields.[N].apiVersion
    optional    string    body    APIVersion defines the version of this resource that this fieldset applies to. The format is "group/version" just like the top-level APIVersionfield. It is necessary to track the version of a field set because it cannotbe automatically converted.
  --spec.volumes.[N].volumeClaim.metadata.managedFields.[N].fieldsType
    optional    string    body    FieldsType is the discriminator for the different fields format and version. There is currently only one possible value: "FieldsV1"
  --spec.volumes.[N].volumeClaim.metadata.managedFields.[N].fieldsV1
    optional    object    body    FieldsV1 stores a set of fields in a data structure like a Trie, in JSON format.
    
    Each key is either a '.' representing the field itself, and will always map to an empty set, or a string representing a sub-field or item. The string will follow one of these four formats: 'f:<name>', where <name> is the name of a field in a struct, or key in a map 'v:<value>', where <value> is the exact json formatted value of a list item 'i:<index>', where <index> is position of a item in a list 'k:<keys>', where <keys> is a map of  a list item's key fields to their unique values If a key maps to an empty Fields value, the field that key represents is part of the set.
    
    The exact format is defined in sigs.k8s.io/structured-merge-diff
  --spec.volumes.[N].volumeClaim.metadata.managedFields.[N].manager
    optional    string    body    Manager is an identifier of the workflow managing these fields.
  --spec.volumes.[N].volumeClaim.metadata.managedFields.[N].operation
    optional    string    body    Operation is the type of operation which lead to this ManagedFieldsEntrybeing created. The only valid values for this field are 'Apply' and 'Update'.
  --spec.volumes.[N].volumeClaim.metadata.managedFields.[N].time
    optional    string    body    Time is a wrapper around time.Time which supports correct marshalingto YAML and JSON. Wrappers are provided for many of the factory methods thatthe time package offers.
  --spec.volumes.[N].volumeClaim.metadata.name
    optional    string    body    Name must be unique within a namespace. Is required when creating resources, although some resources may allow a client to request the generation of an appropriate name automatically. Name is primarily intended for creation idempotence and configuration definition. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/identifiers#names
  --spec.volumes.[N].volumeClaim.metadata.namespace
    optional    string    body    Namespace defines the space within which each name must be unique. An empty namespace is equivalent to the "default" namespace, but "default" is the canonical representation. Not all objects are required to be scoped to a namespace - the value of this field for those objects will be empty.
    
    Must be a DNS_LABEL. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/namespaces
  --spec.volumes.[N].volumeClaim.metadata.ownerReferences.[N].apiVersion
    optional    string    body    API version of the referent.
  --spec.volumes.[N].volumeClaim.metadata.ownerReferences.[N].blockOwnerDeletion
    optional    boolean    body    If true, AND if the owner has the "foregroundDeletion" finalizer,then the owner cannot be deleted from the key-value store until this referenceis removed. Defaults to false. To set this field, a user needs "delete"permission of the owner, otherwise 422 (Unprocessable Entity) will be returned.
  --spec.volumes.[N].volumeClaim.metadata.ownerReferences.[N].controller
    optional    boolean    body    If true, this reference points to the managing controller.
  --spec.volumes.[N].volumeClaim.metadata.ownerReferences.[N].kind
    optional    string    body    Kind of the referent. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  --spec.volumes.[N].volumeClaim.metadata.ownerReferences.[N].name
    optional    string    body    Name of the referent. More info: http://kubernetes.io/docs/user-guide/identifiers#names
  --spec.volumes.[N].volumeClaim.metadata.ownerReferences.[N].uid
    optional    string    body    UID of the referent. More info: http://kubernetes.io/docs/user-guide/identifiers#uids
  --spec.volumes.[N].volumeClaim.metadata.resourceVersion
    optional    string    body    An opaque value that represents the internal version of this object that can be used by clients to determine when objects have changed. May be used for optimistic concurrency, change detection, and the watch operation on a resource or set of resources. Clients must treat these values as opaque and passed unmodified back to the server. They may only be valid for a particular resource or set of resources.
    
    Populated by the system. Read-only. Value must be treated as opaque by clients and . More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#concurrency-control-and-consistency
  --spec.volumes.[N].volumeClaim.metadata.selfLink
    optional    string    body    SelfLink is a URL representing this object. Populated by the system. Read-only.
    
    DEPRECATED Kubernetes will stop propagating this field in 1.20 release and the field is planned to be removed in 1.21 release.
  --spec.volumes.[N].volumeClaim.metadata.uid
    optional    string    body    UID is the unique in time and space value for this object. It is typically generated by the server on successful creation of a resource and is not allowed to change on PUT operations.
    
    Populated by the system. Read-only. More info: http://kubernetes.io/docs/user-guide/identifiers#uids
  --spec.volumes.[N].volumeClaim.spec.accessModes.[N]
    optional    array<string>    body    AccessModes contains the desired access modes the volume should have. More info: https://kubernetes.io/docs/concepts/storage/persistent-volumes#access-modes-1
  --spec.volumes.[N].volumeClaim.spec.dataSource.apiGroup
    optional    string    body    APIGroup is the group for the resource being referenced. If APIGroupis not specified, the specified Kind must be in the core API group. Forany other third-party types, APIGroup is required.
  --spec.volumes.[N].volumeClaim.spec.dataSource.kind
    optional    string    body    Kind is the type of resource being referenced
  --spec.volumes.[N].volumeClaim.spec.dataSource.name
    optional    string    body    Name is the name of resource being referenced
  --spec.volumes.[N].volumeClaim.spec.resources.limits.{*}
    optional    string    body    Limits describes the maximum amount of compute resources allowed. More info: https://kubernetes.io/docs/concepts/configuration/manage-compute-resources-container/
  --spec.volumes.[N].volumeClaim.spec.resources.requests.{*}
    optional    string    body    Requests describes the minimum amount of compute resources required. If Requests is omitted for a container, it defaults to Limits if that is explicitly specified, otherwise to an implementation-defined value. More info: https://kubernetes.io/docs/concepts/configuration/manage-compute-resources-container/
  --spec.volumes.[N].volumeClaim.spec.selector.matchExpressions.[N].key
    optional    string    body    key is the label key that the selector applies to.
  --spec.volumes.[N].volumeClaim.spec.selector.matchExpressions.[N].operator
    optional    string    body    operator represents a key's relationship to a set of values.Valid operators are In, NotIn, Exists and DoesNotExist.
  --spec.volumes.[N].volumeClaim.spec.selector.matchExpressions.[N].values.[N]
    optional    array<string>    body    values is an array of string values. If the operator is In orNotIn, the values array must be non-empty. If the operator is Exists orDoesNotExist, the values array must be empty. This array is replaced duringa strategic merge patch.
  --spec.volumes.[N].volumeClaim.spec.selector.matchLabels.{*}
    optional    string    body    matchLabels is a map of {key,value} pairs. A single {key,value}in the matchLabels map is equivalent to an element of matchExpressions,whose key field is "key", the operator is "In", and the values array containsonly "value". The requirements are ANDed.
  --spec.volumes.[N].volumeClaim.spec.storageClassName
    optional    string    body    Name of the StorageClass required by the claim. More info: https://kubernetes.io/docs/concepts/storage/persistent-volumes#class-1
  --spec.volumes.[N].volumeClaim.spec.volumeMode
    optional    string    body    volumeMode defines what type of volume is required by the claim.Value of Filesystem is implied when not included in claim spec.
  --spec.volumes.[N].volumeClaim.spec.volumeName
    optional    string    body    VolumeName is the binding reference to the PersistentVolume backingthis claim.
  --spec.volumes.[N].volumeClaim.status.accessModes.[N]
    optional    array<string>    body    AccessModes contains the actual access modes the volume backing the PVC has. More info: https://kubernetes.io/docs/concepts/storage/persistent-volumes#access-modes-1
  --spec.volumes.[N].volumeClaim.status.capacity.{*}
    optional    string    body    Represents the actual resources of the underlying volume.
  --spec.volumes.[N].volumeClaim.status.conditions.[N].lastProbeTime
    optional    string    body    Time is a wrapper around time.Time which supports correct marshalingto YAML and JSON. Wrappers are provided for many of the factory methods thatthe time package offers.
  --spec.volumes.[N].volumeClaim.status.conditions.[N].lastTransitionTime
    optional    string    body    Time is a wrapper around time.Time which supports correct marshalingto YAML and JSON. Wrappers are provided for many of the factory methods thatthe time package offers.
  --spec.volumes.[N].volumeClaim.status.conditions.[N].message
    optional    string    body    Human-readable message indicating details about last transition.
  --spec.volumes.[N].volumeClaim.status.conditions.[N].reason
    optional    string    body    Unique, this should be a short, machine understandable stringthat gives the reason for condition's last transition. If it reports "ResizeStarted"that means the underlying persistent volume is being resized.
  --spec.volumes.[N].volumeClaim.status.conditions.[N].status
    optional    string    body    status is the status of the condition.
  --spec.volumes.[N].volumeClaim.status.conditions.[N].type
    optional    string    body    type is the type of the condition.
  --spec.volumes.[N].volumeClaim.status.phase
    optional    string    body    Phase represents the current phase of PersistentVolumeClaim.
  --spec.volumes.[N].volumeClaimName
    optional    string    body    The name of the volume claim.
  --status.ControlledResources.{*}
    optional    string    body    All of the resources that are controlled by this job.
  --status.Succeeded
    optional    integer    body    The number of pods which reached phase Succeeded.
  --status.failed
    optional    integer    body    The number of pods which reached phase Failed.
  --status.minAvailable
    optional    integer    body    The minimal available pods to run for this Job
  --status.pending
    optional    integer    body    The number of pending pods.
  --status.retryCount
    optional    integer    body    The number that volcano retried to submit the job.
  --status.running
    optional    integer    body    The number of running pods.
  --status.state.message
    optional    string    body    Human-readable message indicating details about last transition.
  --status.state.phase
    optional    string    body    The phase of Job
  --status.state.reason
    optional    string    body    Unique, one-word, CamelCase reason for the condition's last transition.
  --status.version
    optional    integer    body    Job's current version
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCI replaceBatchVolcanoShV1alpha1NamespacedJob/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCI replaceBatchVolcanoShV1alpha1NamespacedJob/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "apiVersion": "string",
    "kind": "string",
    "metadata": {
      "annotations": {
        "{*}": "value"
      },
      "clusterName": "string",
      "creationTimestamp": "string",
      "deletionGracePeriodSeconds": 0,
      "deletionTimestamp": "string",
      "finalizers": [
        {}
      ],
      "generateName": "string",
      "generation": 0,
      "labels": {
        "{*}": "value"
      },
      "managedFields": [
        {
          "apiVersion": "string",
          "fieldsType": "string",
          "fieldsV1": {},
          "manager": "string",
          "operation": "string",
          "time": "string"
        }
      ],
      "name": "string",
      "namespace": "string",
      "ownerReferences": [
        {
          "apiVersion": "string",
          "blockOwnerDeletion": true,
          "controller": true,
          "kind": "string",
          "name": "string",
          "uid": "string"
        }
      ],
      "resourceVersion": "string",
      "selfLink": "string",
      "uid": "string"
    },
    "spec": {
      "maxRetry": 0,
      "minAvailable": 0,
      "plugins": {},
      "policies": [
        {
          "action": "string",
          "event": "string",
          "timeout": {}
        }
      ],
      "queue": "string",
      "schedulerName": "string",
      "tasks": [
        {
          "name": "string",
          "policies": [
            {
              "action": "string",
              "event": "string",
              "timeout": {}
            }
          ],
          "replicas": 0,
          "template": {}
        }
      ],
      "volumes": [
        {
          "mountPath": "string",
          "volumeClaim": {
            "apiVersion": "string",
            "kind": "string",
            "metadata": {
              "annotations": {
                "{*}": "value"
              },
              "clusterName": "string",
              "creationTimestamp": "string",
              "deletionGracePeriodSeconds": 0,
              "deletionTimestamp": "string",
              "finalizers": [
                {}
              ],
              "generateName": "string",
              "generation": 0,
              "labels": {
                "{*}": "value"
              },
              "managedFields": [
                {
                  "apiVersion": "string",
                  "fieldsType": "string",
                  "fieldsV1": {},
                  "manager": "string",
                  "operation": "string",
                  "time": "string"
                }
              ],
              "name": "string",
              "namespace": "string",
              "ownerReferences": [
                {
                  "apiVersion": "string",
                  "blockOwnerDeletion": true,
                  "controller": true,
                  "kind": "string",
                  "name": "string",
                  "uid": "string"
                }
              ],
              "resourceVersion": "string",
              "selfLink": "string",
              "uid": "string"
            },
            "spec": {
              "accessModes": [
                {}
              ],
              "dataSource": {
                "apiGroup": "string",
                "kind": "string",
                "name": "string"
              },
              "resources": {
                "limits": {
                  "{*}": "value"
                },
                "requests": {
                  "{*}": "value"
                }
              },
              "selector": {
                "matchExpressions": [
                  {
                    "key": "string",
                    "operator": "string",
                    "values": [
                      {}
                    ]
                  }
                ],
                "matchLabels": {
                  "{*}": "value"
                }
              },
              "storageClassName": "string",
              "volumeMode": "string",
              "volumeName": "string"
            },
            "status": {
              "accessModes": [
                {}
              ],
              "capacity": {
                "{*}": "value"
              },
              "conditions": [
                {
                  "lastProbeTime": "string",
                  "lastTransitionTime": "string",
                  "message": "string",
                  "reason": "string",
                  "status": "string",
                  "type": "string"
                }
              ],
              "phase": "string"
            }
          },
          "volumeClaimName": "string"
        }
      ]
    },
    "status": {
      "ControlledResources": {
        "{*}": "value"
      },
      "Succeeded": 0,
      "failed": 0,
      "minAvailable": 0,
      "pending": 0,
      "retryCount": 0,
      "running": 0,
      "state": {
        "message": "string",
        "phase": "string",
        "reason": "string"
      },
      "version": 0
    }
  },
  "path": {
    "name": "value",
    "namespace": "value"
  },
  "query": {
    "dryRun": "value",
    "fieldManager": "value",
    "pretty": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CCI replaceBatchVolcanoShV1alpha1NamespacedJob/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  apiVersion
    string    APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/api-conventions.md#resources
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
    array<string>    Must be empty before the object is deleted from the registry.Each entry is an identifier for the responsible component that will removethe entry from the list. If the deletionTimestamp of the object is non-nil,entries in this list can only be removed. Finalizers may be processed andremoved in any order. Order is NOT enforced because it introduces significantrisk of stuck finalizers. finalizers is a shared field, any actor with permissioncan reorder it. If the finalizer list is processed in order, then this canlead to a situation in which the component responsible for the first finalizerin the list is waiting for a signal (field value, external system, or other)produced by a component responsible for a finalizer later in the list, resultingin a deadlock. Without enforced ordering finalizers are free to order amongstthemselves and are not vulnerable to ordering changes in the list.
  metadata.generateName
    string    GenerateName is an optional prefix, used by the server, to generate a unique name ONLY IF the Name field has not been provided. If this field is used, the name returned to the client will be different than the name passed. This value will also be combined with a unique suffix. The provided value has the same validation rules as the Name field, and may be truncated by the length of the suffix required to make the value unique on the server.
    
    If this field is specified and the generated name exists, the server will NOT return a 409 - instead, it will either return 201 Created or 500 with Reason ServerTimeout indicating a unique name could not be found in the time allotted, and the client should retry (optionally after the time indicated in the Retry-After header).
    
    Applied only if Name is not specified. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#idempotency
  metadata.generation
    integer    A sequence number representing a specific generation of the desiredstate. Populated by the system. Read-only.
  metadata.labels.{*}
    string    Map of string keys and values that can be used to organize and categorize (scope and select) objects. May match selectors of replication controllers and services. More info: http://kubernetes.io/docs/user-guide/labels
  metadata.managedFields.[N].apiVersion
    string    APIVersion defines the version of this resource that this fieldset applies to. The format is "group/version" just like the top-level APIVersionfield. It is necessary to track the version of a field set because it cannotbe automatically converted.
  metadata.managedFields.[N].fieldsType
    string    FieldsType is the discriminator for the different fields format and version. There is currently only one possible value: "FieldsV1"
  metadata.managedFields.[N].fieldsV1
    object    FieldsV1 stores a set of fields in a data structure like a Trie, in JSON format.
    
    Each key is either a '.' representing the field itself, and will always map to an empty set, or a string representing a sub-field or item. The string will follow one of these four formats: 'f:<name>', where <name> is the name of a field in a struct, or key in a map 'v:<value>', where <value> is the exact json formatted value of a list item 'i:<index>', where <index> is position of a item in a list 'k:<keys>', where <keys> is a map of  a list item's key fields to their unique values If a key maps to an empty Fields value, the field that key represents is part of the set.
    
    The exact format is defined in sigs.k8s.io/structured-merge-diff
  metadata.managedFields.[N].manager
    string    Manager is an identifier of the workflow managing these fields.
  metadata.managedFields.[N].operation
    string    Operation is the type of operation which lead to this ManagedFieldsEntrybeing created. The only valid values for this field are 'Apply' and 'Update'.
  metadata.managedFields.[N].time
    string    Time is a wrapper around time.Time which supports correct marshalingto YAML and JSON. Wrappers are provided for many of the factory methods thatthe time package offers.
  metadata.name
    string    Name must be unique within a namespace. Is required when creating resources, although some resources may allow a client to request the generation of an appropriate name automatically. Name is primarily intended for creation idempotence and configuration definition. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/identifiers#names
  metadata.namespace
    string    Namespace defines the space within which each name must be unique. An empty namespace is equivalent to the "default" namespace, but "default" is the canonical representation. Not all objects are required to be scoped to a namespace - the value of this field for those objects will be empty.
    
    Must be a DNS_LABEL. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/namespaces
  metadata.ownerReferences.[N].apiVersion
    string    API version of the referent.
  metadata.ownerReferences.[N].blockOwnerDeletion
    boolean    If true, AND if the owner has the "foregroundDeletion" finalizer,then the owner cannot be deleted from the key-value store until this referenceis removed. Defaults to false. To set this field, a user needs "delete"permission of the owner, otherwise 422 (Unprocessable Entity) will be returned.
  metadata.ownerReferences.[N].controller
    boolean    If true, this reference points to the managing controller.
  metadata.ownerReferences.[N].kind
    string    Kind of the referent. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  metadata.ownerReferences.[N].name
    string    Name of the referent. More info: http://kubernetes.io/docs/user-guide/identifiers#names
  metadata.ownerReferences.[N].uid
    string    UID of the referent. More info: http://kubernetes.io/docs/user-guide/identifiers#uids
  metadata.resourceVersion
    string    An opaque value that represents the internal version of this object that can be used by clients to determine when objects have changed. May be used for optimistic concurrency, change detection, and the watch operation on a resource or set of resources. Clients must treat these values as opaque and passed unmodified back to the server. They may only be valid for a particular resource or set of resources.
    
    Populated by the system. Read-only. Value must be treated as opaque by clients and . More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#concurrency-control-and-consistency
  metadata.selfLink
    string    SelfLink is a URL representing this object. Populated by the system. Read-only.
    
    DEPRECATED Kubernetes will stop propagating this field in 1.20 release and the field is planned to be removed in 1.21 release.
  metadata.uid
    string    UID is the unique in time and space value for this object. It is typically generated by the server on successful creation of a resource and is not allowed to change on PUT operations.
    
    Populated by the system. Read-only. More info: http://kubernetes.io/docs/user-guide/identifiers#uids
  spec.maxRetry
    integer    The limit for retrying submiting job, default is 3
  spec.minAvailable
    integer    The minimal available pods to run for this Job
  spec.plugins
    object    Enabled task plugins when creating job.
  spec.policies.[N].action
    string    The action that will be taken to the PodGroup according to Event.One of "Restart", "None". Default to None.
  spec.policies.[N].event
    string    The Event recorded by scheduler; the controller takes actionsaccording to this Event.
  spec.policies.[N].timeout
    object    Timeout is the grace period for controller to take actions. Defaultto nil (take action immediately).
  spec.queue
    string    The name of the queue on which job should been created
  spec.schedulerName
    string    SchedulerName is the default value of `tasks.template.spec.schedulerName`.
  spec.tasks.[N].name
    string    Name specifies the name of tasks
  spec.tasks.[N].policies.[N].action
    string    The action that will be taken to the PodGroup according to Event.One of "Restart", "None". Default to None.
  spec.tasks.[N].policies.[N].event
    string    The Event recorded by scheduler; the controller takes actionsaccording to this Event.
  spec.tasks.[N].policies.[N].timeout
    object    Timeout is the grace period for controller to take actions. Defaultto nil (take action immediately).
  spec.tasks.[N].replicas
    integer    Replicas specifies the replicas of this TaskSpec in Job
  spec.tasks.[N].template
    object    Specifies the pod that will be created for this TaskSpec whenexecuting a Job
  spec.volumes.[N].mountPath
    string    Path within the container at which the volume should be mounted.Must not contain ':'.
  spec.volumes.[N].volumeClaim.apiVersion
    string    APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources
  spec.volumes.[N].volumeClaim.kind
    string    Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  spec.volumes.[N].volumeClaim.metadata.annotations.{*}
    string    Annotations is an unstructured key value map stored with a resource that may be set by external tools to store and retrieve arbitrary metadata. They are not queryable and should be preserved when modifying objects. More info: http://kubernetes.io/docs/user-guide/annotations
  spec.volumes.[N].volumeClaim.metadata.clusterName
    string    The name of the cluster which the object belongs to. This isused to distinguish resources with same name and namespace in differentclusters. This field is not set anywhere right now and apiserver is goingto ignore it if set in create or update request.
  spec.volumes.[N].volumeClaim.metadata.creationTimestamp
    string    Time is a wrapper around time.Time which supports correct marshalingto YAML and JSON. Wrappers are provided for many of the factory methods thatthe time package offers.
  spec.volumes.[N].volumeClaim.metadata.deletionGracePeriodSeconds
    integer    Number of seconds allowed for this object to gracefully terminatebefore it will be removed from the system. Only set when deletionTimestampis also set. May only be shortened. Read-only.
  spec.volumes.[N].volumeClaim.metadata.deletionTimestamp
    string    Time is a wrapper around time.Time which supports correct marshalingto YAML and JSON. Wrappers are provided for many of the factory methods thatthe time package offers.
  spec.volumes.[N].volumeClaim.metadata.finalizers.[N]
    array<string>    Must be empty before the object is deleted from the registry.Each entry is an identifier for the responsible component that will removethe entry from the list. If the deletionTimestamp of the object is non-nil,entries in this list can only be removed. Finalizers may be processed andremoved in any order. Order is NOT enforced because it introduces significantrisk of stuck finalizers. finalizers is a shared field, any actor with permissioncan reorder it. If the finalizer list is processed in order, then this canlead to a situation in which the component responsible for the first finalizerin the list is waiting for a signal (field value, external system, or other)produced by a component responsible for a finalizer later in the list, resultingin a deadlock. Without enforced ordering finalizers are free to order amongstthemselves and are not vulnerable to ordering changes in the list.
  spec.volumes.[N].volumeClaim.metadata.generateName
    string    GenerateName is an optional prefix, used by the server, to generate a unique name ONLY IF the Name field has not been provided. If this field is used, the name returned to the client will be different than the name passed. This value will also be combined with a unique suffix. The provided value has the same validation rules as the Name field, and may be truncated by the length of the suffix required to make the value unique on the server.
    
    If this field is specified and the generated name exists, the server will NOT return a 409 - instead, it will either return 201 Created or 500 with Reason ServerTimeout indicating a unique name could not be found in the time allotted, and the client should retry (optionally after the time indicated in the Retry-After header).
    
    Applied only if Name is not specified. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#idempotency
  spec.volumes.[N].volumeClaim.metadata.generation
    integer    A sequence number representing a specific generation of the desiredstate. Populated by the system. Read-only.
  spec.volumes.[N].volumeClaim.metadata.labels.{*}
    string    Map of string keys and values that can be used to organize and categorize (scope and select) objects. May match selectors of replication controllers and services. More info: http://kubernetes.io/docs/user-guide/labels
  spec.volumes.[N].volumeClaim.metadata.managedFields.[N].apiVersion
    string    APIVersion defines the version of this resource that this fieldset applies to. The format is "group/version" just like the top-level APIVersionfield. It is necessary to track the version of a field set because it cannotbe automatically converted.
  spec.volumes.[N].volumeClaim.metadata.managedFields.[N].fieldsType
    string    FieldsType is the discriminator for the different fields format and version. There is currently only one possible value: "FieldsV1"
  spec.volumes.[N].volumeClaim.metadata.managedFields.[N].fieldsV1
    object    FieldsV1 stores a set of fields in a data structure like a Trie, in JSON format.
    
    Each key is either a '.' representing the field itself, and will always map to an empty set, or a string representing a sub-field or item. The string will follow one of these four formats: 'f:<name>', where <name> is the name of a field in a struct, or key in a map 'v:<value>', where <value> is the exact json formatted value of a list item 'i:<index>', where <index> is position of a item in a list 'k:<keys>', where <keys> is a map of  a list item's key fields to their unique values If a key maps to an empty Fields value, the field that key represents is part of the set.
    
    The exact format is defined in sigs.k8s.io/structured-merge-diff
  spec.volumes.[N].volumeClaim.metadata.managedFields.[N].manager
    string    Manager is an identifier of the workflow managing these fields.
  spec.volumes.[N].volumeClaim.metadata.managedFields.[N].operation
    string    Operation is the type of operation which lead to this ManagedFieldsEntrybeing created. The only valid values for this field are 'Apply' and 'Update'.
  spec.volumes.[N].volumeClaim.metadata.managedFields.[N].time
    string    Time is a wrapper around time.Time which supports correct marshalingto YAML and JSON. Wrappers are provided for many of the factory methods thatthe time package offers.
  spec.volumes.[N].volumeClaim.metadata.name
    string    Name must be unique within a namespace. Is required when creating resources, although some resources may allow a client to request the generation of an appropriate name automatically. Name is primarily intended for creation idempotence and configuration definition. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/identifiers#names
  spec.volumes.[N].volumeClaim.metadata.namespace
    string    Namespace defines the space within which each name must be unique. An empty namespace is equivalent to the "default" namespace, but "default" is the canonical representation. Not all objects are required to be scoped to a namespace - the value of this field for those objects will be empty.
    
    Must be a DNS_LABEL. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/namespaces
  spec.volumes.[N].volumeClaim.metadata.ownerReferences.[N].apiVersion
    string    API version of the referent.
  spec.volumes.[N].volumeClaim.metadata.ownerReferences.[N].blockOwnerDeletion
    boolean    If true, AND if the owner has the "foregroundDeletion" finalizer,then the owner cannot be deleted from the key-value store until this referenceis removed. Defaults to false. To set this field, a user needs "delete"permission of the owner, otherwise 422 (Unprocessable Entity) will be returned.
  spec.volumes.[N].volumeClaim.metadata.ownerReferences.[N].controller
    boolean    If true, this reference points to the managing controller.
  spec.volumes.[N].volumeClaim.metadata.ownerReferences.[N].kind
    string    Kind of the referent. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  spec.volumes.[N].volumeClaim.metadata.ownerReferences.[N].name
    string    Name of the referent. More info: http://kubernetes.io/docs/user-guide/identifiers#names
  spec.volumes.[N].volumeClaim.metadata.ownerReferences.[N].uid
    string    UID of the referent. More info: http://kubernetes.io/docs/user-guide/identifiers#uids
  spec.volumes.[N].volumeClaim.metadata.resourceVersion
    string    An opaque value that represents the internal version of this object that can be used by clients to determine when objects have changed. May be used for optimistic concurrency, change detection, and the watch operation on a resource or set of resources. Clients must treat these values as opaque and passed unmodified back to the server. They may only be valid for a particular resource or set of resources.
    
    Populated by the system. Read-only. Value must be treated as opaque by clients and . More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#concurrency-control-and-consistency
  spec.volumes.[N].volumeClaim.metadata.selfLink
    string    SelfLink is a URL representing this object. Populated by the system. Read-only.
    
    DEPRECATED Kubernetes will stop propagating this field in 1.20 release and the field is planned to be removed in 1.21 release.
  spec.volumes.[N].volumeClaim.metadata.uid
    string    UID is the unique in time and space value for this object. It is typically generated by the server on successful creation of a resource and is not allowed to change on PUT operations.
    
    Populated by the system. Read-only. More info: http://kubernetes.io/docs/user-guide/identifiers#uids
  spec.volumes.[N].volumeClaim.spec.accessModes.[N]
    array<string>    AccessModes contains the desired access modes the volume should have. More info: https://kubernetes.io/docs/concepts/storage/persistent-volumes#access-modes-1
  spec.volumes.[N].volumeClaim.spec.dataSource.apiGroup
    string    APIGroup is the group for the resource being referenced. If APIGroupis not specified, the specified Kind must be in the core API group. Forany other third-party types, APIGroup is required.
  spec.volumes.[N].volumeClaim.spec.dataSource.kind
    string    Kind is the type of resource being referenced
  spec.volumes.[N].volumeClaim.spec.dataSource.name
    string    Name is the name of resource being referenced
  spec.volumes.[N].volumeClaim.spec.resources.limits.{*}
    string    Limits describes the maximum amount of compute resources allowed. More info: https://kubernetes.io/docs/concepts/configuration/manage-compute-resources-container/
  spec.volumes.[N].volumeClaim.spec.resources.requests.{*}
    string    Requests describes the minimum amount of compute resources required. If Requests is omitted for a container, it defaults to Limits if that is explicitly specified, otherwise to an implementation-defined value. More info: https://kubernetes.io/docs/concepts/configuration/manage-compute-resources-container/
  spec.volumes.[N].volumeClaim.spec.selector.matchExpressions.[N].key
    string    key is the label key that the selector applies to.
  spec.volumes.[N].volumeClaim.spec.selector.matchExpressions.[N].operator
    string    operator represents a key's relationship to a set of values.Valid operators are In, NotIn, Exists and DoesNotExist.
  spec.volumes.[N].volumeClaim.spec.selector.matchExpressions.[N].values.[N]
    array<string>    values is an array of string values. If the operator is In orNotIn, the values array must be non-empty. If the operator is Exists orDoesNotExist, the values array must be empty. This array is replaced duringa strategic merge patch.
  spec.volumes.[N].volumeClaim.spec.selector.matchLabels.{*}
    string    matchLabels is a map of {key,value} pairs. A single {key,value}in the matchLabels map is equivalent to an element of matchExpressions,whose key field is "key", the operator is "In", and the values array containsonly "value". The requirements are ANDed.
  spec.volumes.[N].volumeClaim.spec.storageClassName
    string    Name of the StorageClass required by the claim. More info: https://kubernetes.io/docs/concepts/storage/persistent-volumes#class-1
  spec.volumes.[N].volumeClaim.spec.volumeMode
    string    volumeMode defines what type of volume is required by the claim.Value of Filesystem is implied when not included in claim spec.
  spec.volumes.[N].volumeClaim.spec.volumeName
    string    VolumeName is the binding reference to the PersistentVolume backingthis claim.
  spec.volumes.[N].volumeClaim.status.accessModes.[N]
    array<string>    AccessModes contains the actual access modes the volume backing the PVC has. More info: https://kubernetes.io/docs/concepts/storage/persistent-volumes#access-modes-1
  spec.volumes.[N].volumeClaim.status.capacity.{*}
    string    Represents the actual resources of the underlying volume.
  spec.volumes.[N].volumeClaim.status.conditions.[N].lastProbeTime
    string    Time is a wrapper around time.Time which supports correct marshalingto YAML and JSON. Wrappers are provided for many of the factory methods thatthe time package offers.
  spec.volumes.[N].volumeClaim.status.conditions.[N].lastTransitionTime
    string    Time is a wrapper around time.Time which supports correct marshalingto YAML and JSON. Wrappers are provided for many of the factory methods thatthe time package offers.
  spec.volumes.[N].volumeClaim.status.conditions.[N].message
    string    Human-readable message indicating details about last transition.
  spec.volumes.[N].volumeClaim.status.conditions.[N].reason
    string    Unique, this should be a short, machine understandable stringthat gives the reason for condition's last transition. If it reports "ResizeStarted"that means the underlying persistent volume is being resized.
  spec.volumes.[N].volumeClaim.status.conditions.[N].status
    string    status is the status of the condition.
  spec.volumes.[N].volumeClaim.status.conditions.[N].type
    string    type is the type of the condition.
  spec.volumes.[N].volumeClaim.status.phase
    string    Phase represents the current phase of PersistentVolumeClaim.
  spec.volumes.[N].volumeClaimName
    string    The name of the volume claim.
  status.ControlledResources.{*}
    string    All of the resources that are controlled by this job.
  status.Succeeded
    integer    The number of pods which reached phase Succeeded.
  status.failed
    integer    The number of pods which reached phase Failed.
  status.minAvailable
    integer    The minimal available pods to run for this Job
  status.pending
    integer    The number of pending pods.
  status.retryCount
    integer    The number that volcano retried to submit the job.
  status.running
    integer    The number of running pods.
  status.state.message
    string    Human-readable message indicating details about last transition.
  status.state.phase
    string    The phase of Job
  status.state.reason
    string    Unique, one-word, CamelCase reason for the condition's last transition.
  status.version
    integer    Job's current version
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "batch.volcano.sh/v1alpha1",
  "kind": "Job",
  "metadata": {
    "creationTimestamp": "2019-07-11T08:09:41Z",
    "generation": 2,
    "name": "openmpi-hello-2-com",
    "namespace": "zjh-gpu",
    "resourceVersion": "125620754",
    "selfLink": "/apis/batch.volcano.sh/v1alpha1/namespaces/zjh-gpu/jobs/openmpi-hello-2-com",
    "uid": "3bdba739-a3b3-11e9-8865-501d93440997"
  },
  "spec": {
    "minAvailable": 2,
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
                "image": "*.*.*.*:20202/swr/openmpi-hello:3.28",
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
```
### Successful response example (HTTP 201)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
