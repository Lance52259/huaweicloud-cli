# readCoreV1NamespacedResourceQuota

This API is used to query a specified resourcequota.

- Service: CCI (CCI)
- API Version: v1
- Request: `GET /api/v1/namespaces/{{namespace}}/resourcequotas/{{name}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --name
    required    string    path    name of the ResourceQuota
  --namespace
    required    string    path    object name and auth scope, such as for teams and projects
  --exact
    optional    boolean    query    Should the export be exact. Exact export maintains cluster-specificfields like 'Namespace'. Deprecated. Planned for removal in 1.18.
  --export
    optional    boolean    query    Should this value be exported. Export strips fields that a usercan not specify. Deprecated. Planned for removal in 1.18.
  --pretty
    optional    string    query    If 'true', then the output is pretty printed.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCI readCoreV1NamespacedResourceQuota/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCI readCoreV1NamespacedResourceQuota/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "name": "value",
    "namespace": "value"
  },
  "query": {
    "exact": true,
    "export": true,
    "pretty": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CCI readCoreV1NamespacedResourceQuota/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  apiVersion
    string    APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources
  kind
    string    Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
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
  spec.hard.{*}
    string    hard is the set of desired hard limits for each named resource. More info: https://kubernetes.io/docs/concepts/policy/resource-quotas/
  spec.scopeSelector.matchExpressions.[N].operator
    string    Represents a scope's relationship to a set of values. Valid operatorsare In, NotIn, Exists, DoesNotExist.
  spec.scopeSelector.matchExpressions.[N].scopeName
    string    The name of the scope that the selector applies to.
  spec.scopeSelector.matchExpressions.[N].values.[N]
    array<string>    An array of string values. If the operator is In or NotIn, thevalues array must be non-empty. If the operator is Exists or DoesNotExist,the values array must be empty. This array is replaced during a strategicmerge patch.
  spec.scopes.[N]
    array<string>    A collection of filters that must match each object tracked bya quota. If not specified, the quota matches all objects.
  status.hard.{*}
    string    Hard is the set of enforced hard limits for each named resource. More info: https://kubernetes.io/docs/concepts/policy/resource-quotas/
  status.used.{*}
    string    Used is the current observed total usage of the resource in thenamespace.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "v1",
  "kind": "ResourceQuota",
  "metadata": {
    "creationTimestamp": "2022-09-07T06:07:58Z",
    "name": "compute-resources",
    "namespace": "namespace-test",
    "resourceVersion": "42717140",
    "selfLink": "/api/v1/namespaces/namespace-test/resourcequotas/compute-resources",
    "uid": "df6e7f78-717d-48e2-bf41-afab0ba0a3de"
  },
  "spec": {
    "hard": {
      "configmaps": "480k",
      "count/cronjobs.batch": "960",
      "count/deployments.apps": "480",
      "count/ingresses.extensions": "480",
      "count/jobs.batch": "960",
      "count/networks.networking.cci.io": "72",
      "count/statefulsets.apps": "480",
      "limits.cpu": "100k",
      "limits.memory": "800000Gi",
      "persistentvolumeclaims": "960",
      "pods": "480k",
      "requests.nvidia.com/gpu-tesla-p100-16GB": "256",
      "requests.nvidia.com/gpu-tesla-p4": "256",
      "requests.nvidia.com/gpu-tesla-v100-16GB": "256",
      "requests.nvidia.com/gpu-tesla-v100-32GB": "256",
      "secrets": "480k",
      "services": "9600"
    }
  },
  "status": {
    "hard": {
      "configmaps": "480k",
      "count/cronjobs.batch": "960",
      "count/deployments.apps": "480",
      "count/ingresses.extensions": "480",
      "count/jobs.batch": "960",
      "count/networks.networking.cci.io": "72",
      "count/statefulsets.apps": "480",
      "limits.cpu": "100k",
      "limits.memory": "800000Gi",
      "persistentvolumeclaims": "960",
      "pods": "480k",
      "requests.nvidia.com/gpu-tesla-p100-16GB": "256",
      "requests.nvidia.com/gpu-tesla-p4": "256",
      "requests.nvidia.com/gpu-tesla-v100-16GB": "256",
      "requests.nvidia.com/gpu-tesla-v100-32GB": "256",
      "secrets": "480k",
      "services": "9600"
    },
    "used": {
      "configmaps": "0",
      "count/cronjobs.batch": "0",
      "count/deployments.apps": "0",
      "count/ingresses.extensions": "0",
      "count/jobs.batch": "0",
      "count/networks.networking.cci.io": "1",
      "count/statefulsets.apps": "0",
      "limits.cpu": "0",
      "limits.memory": "0",
      "persistentvolumeclaims": "0",
      "pods": "0",
      "requests.nvidia.com/gpu-tesla-p100-16GB": "0",
      "requests.nvidia.com/gpu-tesla-p4": "0",
      "requests.nvidia.com/gpu-tesla-v100-16GB": "0",
      "requests.nvidia.com/gpu-tesla-v100-32GB": "0",
      "secrets": "2",
      "services": "1"
    }
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
