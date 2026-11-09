# createImageSnapshot

This API is used to create an ImageSnapshot.

- Service: CCI (CCI)
- API Version: v2
- Request: `POST /apis/cci/v2/imagesnapshots`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --apiVersion
    optional    string    body    APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources
  --kind
    optional    string    body    Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  --metadata.annotations.{*}
    optional    string    body    Annotations is an unstructured key value map stored with a resource that may be set by external tools to store and retrieve arbitrary metadata. They are not queryable and should be preserved when modifying objects. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/annotations
  --metadata.generateName
    optional    string    body    GenerateName is an optional prefix, used by the server, to generate a unique name ONLY IF the Name field has not been provided. If this field is used, the name returned to the client will be different than the name passed. This value will also be combined with a unique suffix. The provided value has the same validation rules as the Name field, and may be truncated by the length of the suffix required to make the value unique on the server.
    
    If this field is specified and the generated name exists, the server will return a 409.
    
    Applied only if Name is not specified. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#idempotency
  --metadata.labels.{*}
    optional    string    body    Map of string keys and values that can be used to organize and categorize (scope and select) objects. May match selectors of replication controllers and services. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/labels
  --metadata.name
    optional    string    body    Name must be unique within a namespace. Is required when creating resources, although some resources may allow a client to request the generation of an appropriate name automatically. Name is primarily intended for creation idempotence and configuration definition. Cannot be updated. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names#names
  --metadata.namespace
    optional    string    body    Namespace defines the space within which each name must be unique. An empty namespace is equivalent to the "default" namespace, but "default" is the canonical representation. Not all objects are required to be scoped to a namespace - the value of this field for those objects will be empty.
    
    Must be a DNS_LABEL. Cannot be updated. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/namespaces
  --spec.buildingConfig.autoCreateEIP
    optional    boolean    body    AutoCreateEIP indicates that whether to auto create the EIP for the bulling pod to pull images from public network.
  --spec.buildingConfig.autoCreateEIPAttribute.bandwidthChargeMode
    optional    string    body    BandwidthChargeMode id the charging mode of EIP. Default to bandwidth, this is charging according to bandwidth.
  --spec.buildingConfig.autoCreateEIPAttribute.bandwidthID
    optional    string    body    Type of EIP.
  --spec.buildingConfig.autoCreateEIPAttribute.bandwidthSize
    optional    integer    body    BandwidthSize specified bandwidth size of EIP. Default to 5.
  --spec.buildingConfig.autoCreateEIPAttribute.ipVersion
    optional    integer    body    IPVersion specifies the ip version used by pod. Default to 4.
  --spec.buildingConfig.autoCreateEIPAttribute.type
    optional    string    body    Type of EIP.
  --spec.buildingConfig.dnsServers.[N]
    optional    array<string>    body    DNSServers is needed when pulling images using custom dns servers
  --spec.buildingConfig.eipID
    optional    string    body    EIPID is needed when pulling images from public network.
  --spec.buildingConfig.namespace
    optional    string    body    Namespace defines the namespace within which the pod of building imageSnapshot runs.
  --spec.buildingConfig.timeoutMinutes
    optional    integer    body    TimeoutMinutes is the tolerance time (in minutes) for the completion of ImageSnapshot creation. After this time duration, the ImageSnapshot object will be unavailable and the corresponding pod will be deleted. Default is 1440 and the value must range from 30 to 10080.
  --spec.imageSnapshotSize
    optional    integer    body    The size of the imageSnapshot in GitBytes.
  --spec.images.[N].image
    optional    string    body    Name of the reference.
  --spec.registries.[N].imagePullSecret
    optional    string    body    -
  --spec.registries.[N].insecureSkipVerify
    optional    boolean    body    Allow connections to SSL sites without certs, set true.
  --spec.registries.[N].plainHTTP
    optional    boolean    body    If server uses http protocol, set true.
  --spec.registries.[N].server
    optional    string    body    Server is image repository server, eg. registry-1.xx.com.
  --spec.ttlDaysAfterCreated
    optional    integer    body    How long (in days) to retain imageSnapshot after created. Default to nil, which indicates never being deleted.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCI createImageSnapshot/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCI createImageSnapshot/v2 --skeleton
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
      "generateName": "string",
      "labels": {
        "{*}": "value"
      },
      "name": "string",
      "namespace": "string"
    },
    "spec": {
      "buildingConfig": {
        "autoCreateEIP": true,
        "autoCreateEIPAttribute": {
          "bandwidthChargeMode": "string",
          "bandwidthID": "string",
          "bandwidthSize": 0,
          "ipVersion": 0,
          "type": "string"
        },
        "dnsServers": [
          {}
        ],
        "eipID": "string",
        "namespace": "string",
        "timeoutMinutes": 0
      },
      "imageSnapshotSize": 0,
      "images": [
        {
          "image": "string"
        }
      ],
      "registries": [
        {
          "imagePullSecret": "string",
          "insecureSkipVerify": true,
          "plainHTTP": true,
          "server": "string"
        }
      ],
      "ttlDaysAfterCreated": 0
    }
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CCI createImageSnapshot/v2 --cli-profile=profileName --cli-jsonInput=request.json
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
  metadata.creationTimestamp
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  metadata.deletionGracePeriodSeconds
    integer    Number of seconds allowed for this object to gracefully terminate before it will be removed from the system. Only set when deletionTimestamp is also set. May only be shortened. Read-only.
  metadata.deletionTimestamp
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  metadata.finalizers.[N]
    array<string>    Must be empty before the object is deleted from the registry. Each entry is an identifier for the responsible component that will remove the entry from the list. If the deletionTimestamp of the object is non-nil, entries in this list can only be removed. Finalizers may be processed and removed in any order.  Order is NOT enforced because it introduces significant risk of stuck finalizers. finalizers is a shared field, any actor with permission can reorder it. If the finalizer list is processed in order, then this can lead to a situation in which the component responsible for the first finalizer in the list is waiting for a signal (field value, external system, or other) produced by a component responsible for a finalizer later in the list, resulting in a deadlock. Without enforced ordering finalizers are free to order amongst themselves and are not vulnerable to ordering changes in the list.
  metadata.generateName
    string    GenerateName is an optional prefix, used by the server, to generate a unique name ONLY IF the Name field has not been provided. If this field is used, the name returned to the client will be different than the name passed. This value will also be combined with a unique suffix. The provided value has the same validation rules as the Name field, and may be truncated by the length of the suffix required to make the value unique on the server.
    
    If this field is specified and the generated name exists, the server will return a 409.
    
    Applied only if Name is not specified. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#idempotency
  metadata.generation
    integer    A sequence number representing a specific generation of the desired state. Populated by the system. Read-only.
  metadata.labels.{*}
    string    Map of string keys and values that can be used to organize and categorize (scope and select) objects. May match selectors of replication controllers and services. More info: http://kubernetes.io/docs/user-guide/labels
  metadata.name
    string    Name must be unique within a namespace. Is required when creating resources, although some resources may allow a client to request the generation of an appropriate name automatically. Name is primarily intended for creation idempotence and configuration definition. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/identifiers#names
  metadata.namespace
    string    Namespace defines the space within which each name must be unique. An empty namespace is equivalent to the "default" namespace, but "default" is the canonical representation. Not all objects are required to be scoped to a namespace - the value of this field for those objects will be empty.
    
    Must be a DNS_LABEL. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/namespaces
  metadata.ownerReferences.[N].apiVersion
    string    API version of the referent.
  metadata.ownerReferences.[N].blockOwnerDeletion
    boolean    If true, AND if the owner has the "foregroundDeletion" finalizer, then the owner cannot be deleted from the key-value store until this reference is removed. See https://kubernetes.io/docs/concepts/architecture/garbage-collection/#foreground-deletion for how the garbage collector interacts with this field and enforces the foreground deletion. Defaults to false. To set this field, a user needs "delete" permission of the owner, otherwise 422 (Unprocessable Entity) will be returned.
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
    string    Deprecated: selfLink is a legacy read-only field that is no longer populated by the system.
  metadata.uid
    string    UID is the unique in time and space value for this object. It is typically generated by the server on successful creation of a resource and is not allowed to change on PUT operations.
    
    Populated by the system. Read-only. More info: http://kubernetes.io/docs/user-guide/identifiers#uids
  spec.buildingConfig.autoCreateEIP
    boolean    AutoCreateEIP indicates that whether to auto create the EIP for the bulling pod to pull images from public network.
  spec.buildingConfig.autoCreateEIPAttribute.bandwidthChargeMode
    string    BandwidthChargeMode id the charging mode of EIP. Default to bandwidth, this is charging according to bandwidth.
  spec.buildingConfig.autoCreateEIPAttribute.bandwidthID
    string    Type of EIP.
  spec.buildingConfig.autoCreateEIPAttribute.bandwidthSize
    integer    BandwidthSize specified bandwidth size of EIP. Default to 5.
  spec.buildingConfig.autoCreateEIPAttribute.ipVersion
    integer    IPVersion specifies the ip version used by pod. Default to 4.
  spec.buildingConfig.autoCreateEIPAttribute.type
    string    Type of EIP.
  spec.buildingConfig.dnsServers.[N]
    array<string>    DNSServers is needed when pulling images using custom dns servers
  spec.buildingConfig.eipID
    string    EIPID is needed when pulling images from public network.
  spec.buildingConfig.namespace
    string    Namespace defines the namespace within which the pod of building imageSnapshot runs.
  spec.buildingConfig.timeoutMinutes
    integer    TimeoutMinutes is the tolerance time (in minutes) for the completion of ImageSnapshot creation. After this time duration, the ImageSnapshot object will be unavailable and the corresponding pod will be deleted. Default is 1440 and the value must range from 30 to 10080.
  spec.imageSnapshotSize
    integer    The size of the imageSnapshot in GitBytes.
  spec.images.[N].image
    string    Name of the reference.
  spec.registries.[N].imagePullSecret
    string    -
  spec.registries.[N].insecureSkipVerify
    boolean    Allow connections to SSL sites without certs, set true.
  spec.registries.[N].plainHTTP
    boolean    If server uses http protocol, set true.
  spec.registries.[N].server
    string    Server is image repository server, eg. registry-1.xx.com.
  spec.ttlDaysAfterCreated
    integer    How long (in days) to retain imageSnapshot after created. Default to nil, which indicates never being deleted.
  status.expireDateTime
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  status.images.[N].digest
    string    Image digest, like sha265:xxx.
  status.images.[N].image
    string    Name of the reference.
  status.images.[N].sizeBytes
    integer    The size of the image in bytes.
  status.lastUpdatedTime
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  status.message
    string    A human-readable message indicating details about why the imagesnapshot is in this state.
  status.phase
    string    The phase of an ImageSnapshot is a simple, high-level summary of where the ImageSnapshot is in its lifecycle.
  status.reason
    string    Reason is a brief CamelCase string that describes any failure and is meant for machine parsing and tidy display in the CLI.
  status.snapshotID
    string    SnapshotID uniquely identifies a evs snapshot.
  status.snapshotName
    string    Snapshot name of an evs snapshot.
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
    "buildingConfig": {
      "autoCreateEIP": true,
      "autoCreateEIPAttribute": {
        "bandwidthChargeMode": "string",
        "bandwidthID": "string",
        "bandwidthSize": 0,
        "ipVersion": 0,
        "type": "string"
      },
      "dnsServers": [
        "string"
      ],
      "eipID": "string",
      "namespace": "string",
      "timeoutMinutes": 0
    },
    "imageSnapshotSize": 0,
    "images": [
      {
        "image": "string"
      }
    ],
    "registries": [
      {
        "imagePullSecret": "string",
        "insecureSkipVerify": true,
        "plainHTTP": true,
        "server": "string"
      }
    ],
    "ttlDaysAfterCreated": 0
  },
  "status": {
    "expireDateTime": "string",
    "images": [
      {
        "digest": "string",
        "image": "string",
        "sizeBytes": 0
      }
    ],
    "lastUpdatedTime": "string",
    "message": "string",
    "phase": "string",
    "reason": "string",
    "snapshotID": "string",
    "snapshotName": "string"
  }
}
```
### Successful response example (HTTP 201)

```json
{
  "apiVersion": "cci/v2",
  "kind": "ImageSnapshot",
  "metadata": {
    "annotations": {
      "tenant.cci.io/tenant-id": "08a2c8ef8d80d4152ff8c001d0281c03"
    },
    "creationTimestamp": "2025-03-15T03:54:02Z",
    "labels": {
      "sys_enterprise_project_id": "0",
      "tenant.cci.io/tenant-id": "08a2c8ef8d80d4152ff8c001d0281c03",
      "tenant.kubernetes.io/domain-id": "08a2c8ef8180d4150ff5c0012463ee60",
      "tenant.kubernetes.io/project-id": "08a2c8ef8d80d4152ff8c001d0281c03"
    },
    "name": "test-imagesnapshot",
    "resourceVersion": "457278616",
    "uid": "b69253bc-99ba-484a-9ade-666588a7b52d"
  },
  "spec": {
    "buildingConfig": {
      "autoCreateEIPAttribute": {},
      "namespace": "auto-test-converged-namespace"
    },
    "imageSnapshotSize": 30,
    "images": [
      {
        "image": "nginx:stable-alpine-perl"
      }
    ],
    "registries": [
      {
        "imagePullSecret": "imagepull-secret",
        "server": "swr.cn-north-7.xxxxx.com"
      }
    ],
    "ttlDaysAfterCreated": 0
  },
  "status": {
    "phase": "Creating"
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
    "buildingConfig": {
      "autoCreateEIP": true,
      "autoCreateEIPAttribute": {
        "bandwidthChargeMode": "string",
        "bandwidthID": "string",
        "bandwidthSize": 0,
        "ipVersion": 0,
        "type": "string"
      },
      "dnsServers": [
        "string"
      ],
      "eipID": "string",
      "namespace": "string",
      "timeoutMinutes": 0
    },
    "imageSnapshotSize": 0,
    "images": [
      {
        "image": "string"
      }
    ],
    "registries": [
      {
        "imagePullSecret": "string",
        "insecureSkipVerify": true,
        "plainHTTP": true,
        "server": "string"
      }
    ],
    "ttlDaysAfterCreated": 0
  },
  "status": {
    "expireDateTime": "string",
    "images": [
      {
        "digest": "string",
        "image": "string",
        "sizeBytes": 0
      }
    ],
    "lastUpdatedTime": "string",
    "message": "string",
    "phase": "string",
    "reason": "string",
    "snapshotID": "string",
    "snapshotName": "string"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
