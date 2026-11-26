# createCrdYangtseCniV1NamespacedEIPPool

This API is used to create an EIPPool.

- Service: CCI (CCI)
- API Version: v1
- Request: `POST /apis/crd.yangtse.cni/v1/namespaces/{{namespace}}/eippools`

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
  --spec.amount
    optional    integer    body    Amount is the amount of eips need to be create.
  --spec.eipAttributes.alias
    optional    string    body    Alias of PublicIP
  --spec.eipAttributes.bandwidth.chargeMode
    optional    string    body    Bandwidth Charge Mode
  --spec.eipAttributes.bandwidth.id
    optional    string    body    Bandwidth id, only useful for WHOLE bandwidth share type
  --spec.eipAttributes.bandwidth.name
    optional    string    body    Bandwidth name, only useful for PER bandwidth share type
  --spec.eipAttributes.bandwidth.shareType
    optional    string    body    Bandwidth Share Type
  --spec.eipAttributes.bandwidth.size
    optional    integer    body    Bandwidth size
  --spec.eipAttributes.ipVersion
    optional    integer    body    IP Version of PublicIP
  --spec.eipAttributes.networkType
    optional    string    body    Network Type of PublicIP
  --spec.eips.[N]
    optional    array<string>    body    EIPs used to generate EIP resources.
  --status.associates.{*}.attachment.freeTimestamp
    optional    string    body    Timestamp of NeutronPort be to FixedPreBound or FixedUnBoundphase
  --status.associates.{*}.attachment.neutronPortName
    optional    string    body    NeutronPortName is NeutronPort name which associated.
  --status.associates.{*}.attachment.neutronPortNamespace
    optional    string    body    NeutronPortNamespace is NeutronPort namespace which associated.
  --status.associates.{*}.attachment.nodeName
    optional    string    body    NodeName is node name where the NeutronPort resides, mustwith phase Bound, PreBound or FixedBound.
  --status.associates.{*}.attachment.podName
    optional    string    body    Pod name
  --status.associates.{*}.attachment.podNamespace
    optional    string    body    Pod Namespace
  --status.associates.{*}.privateIP.id
    optional    string    body    Port ID or EIP ID
  --status.associates.{*}.privateIP.ipv4
    optional    string    body    IPv4 is the IPv4 address for traffic from the eni.
  --status.associates.{*}.privateIP.ipv6
    optional    string    body    IPv6 is the IPv6 address for traffic from the eni.
  --status.associates.{*}.privateIP.mac
    optional    string    body    MAC is the MAC address of the endpoint interface.
  --status.associates.{*}.privateIP.status
    optional    string    body    Status of this IP
  --status.eips.[N].alias
    optional    string    body    Alias of the PublicIP
  --status.eips.[N].associateInstanceID
    optional    string    body    Associate instance id
  --status.eips.[N].associateInstanceType
    optional    string    body    Associate instance type
  --status.eips.[N].bandWidthChargeMode
    optional    string    body    Bandwidth charge mode of the PublicIP
  --status.eips.[N].bandwidthShareType
    optional    string    body    Bandwidth share type of the PublicIP
  --status.eips.[N].bandwidthSize
    optional    integer    body    Bandwidth size of the PublicIP
  --status.eips.[N].id
    optional    string    body    The ID of the PublicIP
  --status.eips.[N].ipv4
    optional    string    body    The ipv4 address of the PublicIP
  --status.eips.[N].ipv6
    optional    string    body    The ipv6 address of the PublicIP
  --status.eips.[N].networkType
    optional    string    body    Network Type of PublicIP
  --status.eips.[N].status
    optional    string    body    PublicIP status
  --status.usage
    optional    string    body    Usage is usage of eip in this pool, e.g. 2/10.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCI createCrdYangtseCniV1NamespacedEIPPool/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCI createCrdYangtseCniV1NamespacedEIPPool/v1 --skeleton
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
      "amount": 0,
      "eipAttributes": {
        "alias": "string",
        "bandwidth": {
          "chargeMode": "bandwidth",
          "id": "string",
          "name": "string",
          "shareType": "PER",
          "size": 0
        },
        "ipVersion": 4,
        "networkType": "string"
      },
      "eips": [
        {}
      ]
    },
    "status": {
      "associates": {
        "{*}": {
          "attachment": {
            "freeTimestamp": "string",
            "neutronPortName": "string",
            "neutronPortNamespace": "string",
            "nodeName": "string",
            "podName": "string",
            "podNamespace": "string"
          },
          "privateIP": {
            "id": "string",
            "ipv4": "string",
            "ipv6": "string",
            "mac": "string",
            "status": "string"
          }
        }
      },
      "eips": [
        {
          "alias": "string",
          "associateInstanceID": "string",
          "associateInstanceType": "string",
          "bandWidthChargeMode": "string",
          "bandwidthShareType": "string",
          "bandwidthSize": 0,
          "id": "string",
          "ipv4": "string",
          "ipv6": "string",
          "networkType": "string",
          "status": "string"
        }
      ],
      "usage": "string"
    }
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
hcloud CCI createCrdYangtseCniV1NamespacedEIPPool/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
  spec.amount
    integer    Amount is the amount of eips need to be create.
  spec.eipAttributes.alias
    string    Alias of PublicIP
  spec.eipAttributes.bandwidth.chargeMode
    string    Bandwidth Charge Mode
  spec.eipAttributes.bandwidth.id
    string    Bandwidth id, only useful for WHOLE bandwidth share type
  spec.eipAttributes.bandwidth.name
    string    Bandwidth name, only useful for PER bandwidth share type
  spec.eipAttributes.bandwidth.shareType
    string    Bandwidth Share Type
  spec.eipAttributes.bandwidth.size
    integer    Bandwidth size
  spec.eipAttributes.ipVersion
    integer    IP Version of PublicIP
  spec.eipAttributes.networkType
    string    Network Type of PublicIP
  spec.eips.[N]
    array<string>    EIPs used to generate EIP resources.
  status.associates.{*}.attachment.freeTimestamp
    string    Timestamp of NeutronPort be to FixedPreBound or FixedUnBoundphase
  status.associates.{*}.attachment.neutronPortName
    string    NeutronPortName is NeutronPort name which associated.
  status.associates.{*}.attachment.neutronPortNamespace
    string    NeutronPortNamespace is NeutronPort namespace which associated.
  status.associates.{*}.attachment.nodeName
    string    NodeName is node name where the NeutronPort resides, mustwith phase Bound, PreBound or FixedBound.
  status.associates.{*}.attachment.podName
    string    Pod name
  status.associates.{*}.attachment.podNamespace
    string    Pod Namespace
  status.associates.{*}.privateIP.id
    string    Port ID or EIP ID
  status.associates.{*}.privateIP.ipv4
    string    IPv4 is the IPv4 address for traffic from the eni.
  status.associates.{*}.privateIP.ipv6
    string    IPv6 is the IPv6 address for traffic from the eni.
  status.associates.{*}.privateIP.mac
    string    MAC is the MAC address of the endpoint interface.
  status.associates.{*}.privateIP.status
    string    Status of this IP
  status.eips.[N].alias
    string    Alias of the PublicIP
  status.eips.[N].associateInstanceID
    string    Associate instance id
  status.eips.[N].associateInstanceType
    string    Associate instance type
  status.eips.[N].bandWidthChargeMode
    string    Bandwidth charge mode of the PublicIP
  status.eips.[N].bandwidthShareType
    string    Bandwidth share type of the PublicIP
  status.eips.[N].bandwidthSize
    integer    Bandwidth size of the PublicIP
  status.eips.[N].id
    string    The ID of the PublicIP
  status.eips.[N].ipv4
    string    The ipv4 address of the PublicIP
  status.eips.[N].ipv6
    string    The ipv6 address of the PublicIP
  status.eips.[N].networkType
    string    Network Type of PublicIP
  status.eips.[N].status
    string    PublicIP status
  status.usage
    string    Usage is usage of eip in this pool, e.g. 2/10.
```

## Output Examples

### Successful response example (HTTP 200)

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
  "spec": {
    "amount": 0,
    "eipAttributes": {
      "alias": "string",
      "bandwidth": {
        "chargeMode": "bandwidth",
        "id": "string",
        "name": "string",
        "shareType": "PER",
        "size": 0
      },
      "ipVersion": 4,
      "networkType": "string"
    },
    "eips": [
      "string"
    ]
  },
  "status": {
    "associates": {
      "{*}": {
        "attachment": {
          "freeTimestamp": "string",
          "neutronPortName": "string",
          "neutronPortNamespace": "string",
          "nodeName": "string",
          "podName": "string",
          "podNamespace": "string"
        },
        "privateIP": {
          "id": "string",
          "ipv4": "string",
          "ipv6": "string",
          "mac": "string",
          "status": "string"
        }
      }
    },
    "eips": [
      {
        "alias": "string",
        "associateInstanceID": "string",
        "associateInstanceType": "string",
        "bandWidthChargeMode": "string",
        "bandwidthShareType": "string",
        "bandwidthSize": 0,
        "id": "string",
        "ipv4": "string",
        "ipv6": "string",
        "networkType": "string",
        "status": "string"
      }
    ],
    "usage": "string"
  }
}
```
### Successful response example (HTTP 201)

```json
{
  "apiVersion": "crd.yangtse.cni/v1",
  "kind": "EIPPool",
  "metadata": {
    "creationTimestamp": "2023-04-23T06:36:06Z",
    "generation": 1,
    "name": "eippool-test",
    "namespace": "auto-test-namespace",
    "resourceVersion": "290279663",
    "selfLink": "/apis/crd.yangtse.cni/v1/namespaces/auto-test-namespace/eippools/eippool-test",
    "uid": "446b63bb-c1f1-4eb2-8bdf-b77823881d37"
  },
  "spec": {
    "amount": 2,
    "eipAttributes": {
      "bandwidth": {
        "chargeMode": "bandwidth",
        "name": "eippool-test",
        "shareType": "PER",
        "size": 5
      },
      "ipVersion": 4,
      "networkType": "5_g-vm"
    }
  }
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
  "spec": {
    "amount": 0,
    "eipAttributes": {
      "alias": "string",
      "bandwidth": {
        "chargeMode": "bandwidth",
        "id": "string",
        "name": "string",
        "shareType": "PER",
        "size": 0
      },
      "ipVersion": 4,
      "networkType": "string"
    },
    "eips": [
      "string"
    ]
  },
  "status": {
    "associates": {
      "{*}": {
        "attachment": {
          "freeTimestamp": "string",
          "neutronPortName": "string",
          "neutronPortNamespace": "string",
          "nodeName": "string",
          "podName": "string",
          "podNamespace": "string"
        },
        "privateIP": {
          "id": "string",
          "ipv4": "string",
          "ipv6": "string",
          "mac": "string",
          "status": "string"
        }
      }
    },
    "eips": [
      {
        "alias": "string",
        "associateInstanceID": "string",
        "associateInstanceType": "string",
        "bandWidthChargeMode": "string",
        "bandwidthShareType": "string",
        "bandwidthSize": 0,
        "id": "string",
        "ipv4": "string",
        "ipv6": "string",
        "networkType": "string",
        "status": "string"
      }
    ],
    "usage": "string"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
