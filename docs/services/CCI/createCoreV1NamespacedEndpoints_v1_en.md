# createCoreV1NamespacedEndpoints

This API is used to create an endpoint.

- Service: CCI (CCI)
- API Version: v1
- Request: `POST /api/v1/namespaces/{{namespace}}/endpoints`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --namespace
    required    string    path    object name and auth scope, such as for teams and projects
  --dryRun
    optional    string    query    When present, indicates that modifications should not be persisted. An invalid or unrecognized dryRun directive will result in an error response and no further processing of the request. Valid values are: - All: all dry run stages will be processed
  --fieldManager
    optional    string    query    fieldManager is a name associated with the actor or entity thatis making these changes. The value must be less than or 128 characters long,and only contain printable characters, as defined by https://golang.org/pkg/unicode/#IsPrint.
  --pretty
    optional    string    query    If 'true', then the output is pretty printed.
  --apiVersion
    optional    string    body    APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources
  --kind
    optional    string    body    Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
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
  --subsets.[N].addresses.[N].hostname
    optional    string    body    The Hostname of this endpoint
  --subsets.[N].addresses.[N].ip
    optional    string    body    The IP of this endpoint. May not be loopback (127.0.0.0/8), link-local(169.254.0.0/16), or link-local multicast ((224.0.0.0/24). IPv6 is alsoaccepted but not fully supported on all platforms. Also, certain kubernetescomponents, like kube-proxy, are not IPv6 ready.
  --subsets.[N].addresses.[N].nodeName
    optional    string    body    Optional: Node hosting this endpoint. This can be used to determine endpoints local to a node.
  --subsets.[N].addresses.[N].targetRef.apiVersion
    optional    string    body    API version of the referent.
  --subsets.[N].addresses.[N].targetRef.fieldPath
    optional    string    body    If referring to a piece of an object instead of an entire object, this string should contain a valid JSON/Go field access statement, such as desiredState.manifest.containers[2]. For example, if the object reference is to a container within a pod, this would take on a value like: "spec.containers{name}" (where "name" refers to the name of the container that triggered the event) or if no container name is specified "spec.containers[2]" (container with index 2 in this pod). This syntax is chosen only to have some well-defined way of referencing a part of an object.
  --subsets.[N].addresses.[N].targetRef.kind
    optional    string    body    Kind of the referent. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  --subsets.[N].addresses.[N].targetRef.name
    optional    string    body    Name of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  --subsets.[N].addresses.[N].targetRef.namespace
    optional    string    body    Namespace of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/namespaces/
  --subsets.[N].addresses.[N].targetRef.resourceVersion
    optional    string    body    Specific resourceVersion to which this reference is made, if any. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#concurrency-control-and-consistency
  --subsets.[N].addresses.[N].targetRef.uid
    optional    string    body    UID of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#uids
  --subsets.[N].notReadyAddresses.[N].hostname
    optional    string    body    The Hostname of this endpoint
  --subsets.[N].notReadyAddresses.[N].ip
    optional    string    body    The IP of this endpoint. May not be loopback (127.0.0.0/8), link-local(169.254.0.0/16), or link-local multicast ((224.0.0.0/24). IPv6 is alsoaccepted but not fully supported on all platforms. Also, certain kubernetescomponents, like kube-proxy, are not IPv6 ready.
  --subsets.[N].notReadyAddresses.[N].nodeName
    optional    string    body    Optional: Node hosting this endpoint. This can be used to determine endpoints local to a node.
  --subsets.[N].notReadyAddresses.[N].targetRef.apiVersion
    optional    string    body    API version of the referent.
  --subsets.[N].notReadyAddresses.[N].targetRef.fieldPath
    optional    string    body    If referring to a piece of an object instead of an entire object, this string should contain a valid JSON/Go field access statement, such as desiredState.manifest.containers[2]. For example, if the object reference is to a container within a pod, this would take on a value like: "spec.containers{name}" (where "name" refers to the name of the container that triggered the event) or if no container name is specified "spec.containers[2]" (container with index 2 in this pod). This syntax is chosen only to have some well-defined way of referencing a part of an object.
  --subsets.[N].notReadyAddresses.[N].targetRef.kind
    optional    string    body    Kind of the referent. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  --subsets.[N].notReadyAddresses.[N].targetRef.name
    optional    string    body    Name of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  --subsets.[N].notReadyAddresses.[N].targetRef.namespace
    optional    string    body    Namespace of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/namespaces/
  --subsets.[N].notReadyAddresses.[N].targetRef.resourceVersion
    optional    string    body    Specific resourceVersion to which this reference is made, if any. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#concurrency-control-and-consistency
  --subsets.[N].notReadyAddresses.[N].targetRef.uid
    optional    string    body    UID of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#uids
  --subsets.[N].ports.[N].appProtocol
    optional    string    body    The application protocol for this port. This field follows standardKubernetes label syntax. Un-prefixed names are reserved for IANA standardservice names (as per RFC-6335 and http://www.iana.org/assignments/service-names).Non-standard protocols should use prefixed names such as mycompany.com/my-custom-protocol.This is a beta field that is guarded by the ServiceAppProtocol feature gateand enabled by default.
  --subsets.[N].ports.[N].name
    optional    string    body    The name of this port. This must match the 'name' field in thecorresponding ServicePort. Must be a DNS_LABEL. Optional only if one portis defined.
  --subsets.[N].ports.[N].port
    optional    integer    body    The port number of the endpoint.
  --subsets.[N].ports.[N].protocol
    optional    string    body    The IP protocol for this port. Must be UDP, TCP, or SCTP. Defaultis TCP.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCI createCoreV1NamespacedEndpoints/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCI createCoreV1NamespacedEndpoints/v1 --skeleton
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
    "subsets": [
      {
        "addresses": [
          {
            "hostname": "string",
            "ip": "string",
            "nodeName": "string",
            "targetRef": {
              "apiVersion": "string",
              "fieldPath": "string",
              "kind": "string",
              "name": "string",
              "namespace": "string",
              "resourceVersion": "string",
              "uid": "string"
            }
          }
        ],
        "notReadyAddresses": [
          {
            "hostname": "string",
            "ip": "string",
            "nodeName": "string",
            "targetRef": {
              "apiVersion": "string",
              "fieldPath": "string",
              "kind": "string",
              "name": "string",
              "namespace": "string",
              "resourceVersion": "string",
              "uid": "string"
            }
          }
        ],
        "ports": [
          {
            "appProtocol": "string",
            "name": "string",
            "port": 0,
            "protocol": "string"
          }
        ]
      }
    ]
  },
  "path": {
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
hcloud CCI createCoreV1NamespacedEndpoints/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
  subsets.[N].addresses.[N].hostname
    string    The Hostname of this endpoint
  subsets.[N].addresses.[N].ip
    string    The IP of this endpoint. May not be loopback (127.0.0.0/8), link-local(169.254.0.0/16), or link-local multicast ((224.0.0.0/24). IPv6 is alsoaccepted but not fully supported on all platforms. Also, certain kubernetescomponents, like kube-proxy, are not IPv6 ready.
  subsets.[N].addresses.[N].nodeName
    string    Optional: Node hosting this endpoint. This can be used to determine endpoints local to a node.
  subsets.[N].addresses.[N].targetRef.apiVersion
    string    API version of the referent.
  subsets.[N].addresses.[N].targetRef.fieldPath
    string    If referring to a piece of an object instead of an entire object, this string should contain a valid JSON/Go field access statement, such as desiredState.manifest.containers[2]. For example, if the object reference is to a container within a pod, this would take on a value like: "spec.containers{name}" (where "name" refers to the name of the container that triggered the event) or if no container name is specified "spec.containers[2]" (container with index 2 in this pod). This syntax is chosen only to have some well-defined way of referencing a part of an object.
  subsets.[N].addresses.[N].targetRef.kind
    string    Kind of the referent. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  subsets.[N].addresses.[N].targetRef.name
    string    Name of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  subsets.[N].addresses.[N].targetRef.namespace
    string    Namespace of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/namespaces/
  subsets.[N].addresses.[N].targetRef.resourceVersion
    string    Specific resourceVersion to which this reference is made, if any. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#concurrency-control-and-consistency
  subsets.[N].addresses.[N].targetRef.uid
    string    UID of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#uids
  subsets.[N].notReadyAddresses.[N].hostname
    string    The Hostname of this endpoint
  subsets.[N].notReadyAddresses.[N].ip
    string    The IP of this endpoint. May not be loopback (127.0.0.0/8), link-local(169.254.0.0/16), or link-local multicast ((224.0.0.0/24). IPv6 is alsoaccepted but not fully supported on all platforms. Also, certain kubernetescomponents, like kube-proxy, are not IPv6 ready.
  subsets.[N].notReadyAddresses.[N].nodeName
    string    Optional: Node hosting this endpoint. This can be used to determine endpoints local to a node.
  subsets.[N].notReadyAddresses.[N].targetRef.apiVersion
    string    API version of the referent.
  subsets.[N].notReadyAddresses.[N].targetRef.fieldPath
    string    If referring to a piece of an object instead of an entire object, this string should contain a valid JSON/Go field access statement, such as desiredState.manifest.containers[2]. For example, if the object reference is to a container within a pod, this would take on a value like: "spec.containers{name}" (where "name" refers to the name of the container that triggered the event) or if no container name is specified "spec.containers[2]" (container with index 2 in this pod). This syntax is chosen only to have some well-defined way of referencing a part of an object.
  subsets.[N].notReadyAddresses.[N].targetRef.kind
    string    Kind of the referent. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  subsets.[N].notReadyAddresses.[N].targetRef.name
    string    Name of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  subsets.[N].notReadyAddresses.[N].targetRef.namespace
    string    Namespace of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/namespaces/
  subsets.[N].notReadyAddresses.[N].targetRef.resourceVersion
    string    Specific resourceVersion to which this reference is made, if any. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#concurrency-control-and-consistency
  subsets.[N].notReadyAddresses.[N].targetRef.uid
    string    UID of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#uids
  subsets.[N].ports.[N].appProtocol
    string    The application protocol for this port. This field follows standardKubernetes label syntax. Un-prefixed names are reserved for IANA standardservice names (as per RFC-6335 and http://www.iana.org/assignments/service-names).Non-standard protocols should use prefixed names such as mycompany.com/my-custom-protocol.This is a beta field that is guarded by the ServiceAppProtocol feature gateand enabled by default.
  subsets.[N].ports.[N].name
    string    The name of this port. This must match the 'name' field in thecorresponding ServicePort. Must be a DNS_LABEL. Optional only if one portis defined.
  subsets.[N].ports.[N].port
    integer    The port number of the endpoint.
  subsets.[N].ports.[N].protocol
    string    The IP protocol for this port. Must be UDP, TCP, or SCTP. Defaultis TCP.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "v1",
  "kind": "Endpoints",
  "metadata": {
    "creationTimestamp": "2023-03-28T13:55:52Z",
    "name": "test-endpoint",
    "namespace": "test-namespace",
    "resourceVersion": "263538673",
    "selfLink": "/api/v1/namespaces/test-namespace/endpoints/test-endpoint",
    "uid": "3907aa64-c3f3-4de0-b938-9d23e8d12f94"
  },
  "subsets": [
    {
      "addresses": [
        {
          "ip": "192.168.226.222",
          "targetRef": {
            "kind": "Pod",
            "name": "nginx-686bccd6f-ccsqb",
            "namespace": "test-namespace",
            "resourceVersion": "262055491",
            "uid": "ae417968-4f69-40da-9228-2434671e9c66"
          }
        }
      ],
      "ports": [
        {
          "name": "service0",
          "port": 80,
          "protocol": "TCP"
        }
      ]
    }
  ]
}
```
### Successful response example (HTTP 201)

```json
{
  "apiVersion": "string",
  "kind": "string",
  "metadata": {
    "annotations": {
      "{*}": "string"
    },
    "clusterName": "string",
    "creationTimestamp": "string",
    "deletionGracePeriodSeconds": 0,
    "deletionTimestamp": "string",
    "finalizers": [
      "string"
    ],
    "generateName": "string",
    "generation": 0,
    "labels": {
      "{*}": "string"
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
  "subsets": [
    {
      "addresses": [
        {
          "hostname": "string",
          "ip": "string",
          "nodeName": "string",
          "targetRef": {
            "apiVersion": "string",
            "fieldPath": "string",
            "kind": "string",
            "name": "string",
            "namespace": "string",
            "resourceVersion": "string",
            "uid": "string"
          }
        }
      ],
      "notReadyAddresses": [
        {
          "hostname": "string",
          "ip": "string",
          "nodeName": "string",
          "targetRef": {
            "apiVersion": "string",
            "fieldPath": "string",
            "kind": "string",
            "name": "string",
            "namespace": "string",
            "resourceVersion": "string",
            "uid": "string"
          }
        }
      ],
      "ports": [
        {
          "appProtocol": "string",
          "name": "string",
          "port": 0,
          "protocol": "string"
        }
      ]
    }
  ]
}
```
### Successful response example (HTTP 202)

```json
{
  "apiVersion": "string",
  "kind": "string",
  "metadata": {
    "annotations": {
      "{*}": "string"
    },
    "clusterName": "string",
    "creationTimestamp": "string",
    "deletionGracePeriodSeconds": 0,
    "deletionTimestamp": "string",
    "finalizers": [
      "string"
    ],
    "generateName": "string",
    "generation": 0,
    "labels": {
      "{*}": "string"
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
  "subsets": [
    {
      "addresses": [
        {
          "hostname": "string",
          "ip": "string",
          "nodeName": "string",
          "targetRef": {
            "apiVersion": "string",
            "fieldPath": "string",
            "kind": "string",
            "name": "string",
            "namespace": "string",
            "resourceVersion": "string",
            "uid": "string"
          }
        }
      ],
      "notReadyAddresses": [
        {
          "hostname": "string",
          "ip": "string",
          "nodeName": "string",
          "targetRef": {
            "apiVersion": "string",
            "fieldPath": "string",
            "kind": "string",
            "name": "string",
            "namespace": "string",
            "resourceVersion": "string",
            "uid": "string"
          }
        }
      ],
      "ports": [
        {
          "appProtocol": "string",
          "name": "string",
          "port": 0,
          "protocol": "string"
        }
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
