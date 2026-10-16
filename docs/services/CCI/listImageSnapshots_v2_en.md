# listImageSnapshots

This API is used to query details about all ImageSnapshots of a user.

- Service: CCI (CCI)
- API Version: v2
- Request: `GET /apis/cci/v2/imagesnapshots`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud CCI listImageSnapshots/v2 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  apiVersion
    string    APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources
  items.[N].apiVersion
    string    APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources
  items.[N].kind
    string    Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  items.[N].metadata.annotations.{*}
    string    Annotations is an unstructured key value map stored with a resource that may be set by external tools to store and retrieve arbitrary metadata. They are not queryable and should be preserved when modifying objects. More info: http://kubernetes.io/docs/user-guide/annotations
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
    
    If this field is specified and the generated name exists, the server will return a 409.
    
    Applied only if Name is not specified. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#idempotency
  items.[N].metadata.generation
    integer    A sequence number representing a specific generation of the desired state. Populated by the system. Read-only.
  items.[N].metadata.labels.{*}
    string    Map of string keys and values that can be used to organize and categorize (scope and select) objects. May match selectors of replication controllers and services. More info: http://kubernetes.io/docs/user-guide/labels
  items.[N].metadata.name
    string    Name must be unique within a namespace. Is required when creating resources, although some resources may allow a client to request the generation of an appropriate name automatically. Name is primarily intended for creation idempotence and configuration definition. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/identifiers#names
  items.[N].metadata.namespace
    string    Namespace defines the space within which each name must be unique. An empty namespace is equivalent to the "default" namespace, but "default" is the canonical representation. Not all objects are required to be scoped to a namespace - the value of this field for those objects will be empty.
    
    Must be a DNS_LABEL. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/namespaces
  items.[N].metadata.ownerReferences.[N].apiVersion
    string    API version of the referent.
  items.[N].metadata.ownerReferences.[N].blockOwnerDeletion
    boolean    If true, AND if the owner has the "foregroundDeletion" finalizer, then the owner cannot be deleted from the key-value store until this reference is removed. See https://kubernetes.io/docs/concepts/architecture/garbage-collection/#foreground-deletion for how the garbage collector interacts with this field and enforces the foreground deletion. Defaults to false. To set this field, a user needs "delete" permission of the owner, otherwise 422 (Unprocessable Entity) will be returned.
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
    string    Deprecated: selfLink is a legacy read-only field that is no longer populated by the system.
  items.[N].metadata.uid
    string    UID is the unique in time and space value for this object. It is typically generated by the server on successful creation of a resource and is not allowed to change on PUT operations.
    
    Populated by the system. Read-only. More info: http://kubernetes.io/docs/user-guide/identifiers#uids
  items.[N].spec.buildingConfig.autoCreateEIP
    boolean    AutoCreateEIP indicates that whether to auto create the EIP for the bulling pod to pull images from public network.
  items.[N].spec.buildingConfig.autoCreateEIPAttribute.bandwidthChargeMode
    string    BandwidthChargeMode id the charging mode of EIP. Default to bandwidth, this is charging according to bandwidth.
  items.[N].spec.buildingConfig.autoCreateEIPAttribute.bandwidthID
    string    Type of EIP.
  items.[N].spec.buildingConfig.autoCreateEIPAttribute.bandwidthSize
    integer    BandwidthSize specified bandwidth size of EIP. Default to 5.
  items.[N].spec.buildingConfig.autoCreateEIPAttribute.ipVersion
    integer    IPVersion specifies the ip version used by pod. Default to 4.
  items.[N].spec.buildingConfig.autoCreateEIPAttribute.type
    string    Type of EIP.
  items.[N].spec.buildingConfig.dnsServers.[N]
    array<string>    DNSServers is needed when pulling images using custom dns servers
  items.[N].spec.buildingConfig.eipID
    string    EIPID is needed when pulling images from public network.
  items.[N].spec.buildingConfig.namespace
    string    Namespace defines the namespace within which the pod of building imageSnapshot runs.
  items.[N].spec.buildingConfig.timeoutMinutes
    integer    TimeoutMinutes is the tolerance time (in minutes) for the completion of ImageSnapshot creation. After this time duration, the ImageSnapshot object will be unavailable and the corresponding pod will be deleted. Default is 1440 and the value must range from 30 to 10080.
  items.[N].spec.imageSnapshotSize
    integer    The size of the imageSnapshot in GitBytes.
  items.[N].spec.images.[N].image
    string    Name of the reference.
  items.[N].spec.registries.[N].imagePullSecret
    string    -
  items.[N].spec.registries.[N].insecureSkipVerify
    boolean    Allow connections to SSL sites without certs, set true.
  items.[N].spec.registries.[N].plainHTTP
    boolean    If server uses http protocol, set true.
  items.[N].spec.registries.[N].server
    string    Server is image repository server, eg. registry-1.xx.com.
  items.[N].spec.ttlDaysAfterCreated
    integer    How long (in days) to retain imageSnapshot after created. Default to nil, which indicates never being deleted.
  items.[N].status.expireDateTime
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  items.[N].status.images.[N].digest
    string    Image digest, like sha265:xxx.
  items.[N].status.images.[N].image
    string    Name of the reference.
  items.[N].status.images.[N].sizeBytes
    integer    The size of the image in bytes.
  items.[N].status.lastUpdatedTime
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  items.[N].status.message
    string    A human-readable message indicating details about why the imagesnapshot is in this state.
  items.[N].status.phase
    string    The phase of an ImageSnapshot is a simple, high-level summary of where the ImageSnapshot is in its lifecycle.
  items.[N].status.reason
    string    Reason is a brief CamelCase string that describes any failure and is meant for machine parsing and tidy display in the CLI.
  items.[N].status.snapshotID
    string    SnapshotID uniquely identifies a evs snapshot.
  items.[N].status.snapshotName
    string    Snapshot name of an evs snapshot.
  kind
    string    Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  metadata.continue
    string    continue may be set if the user set a limit on the number of items returned, and indicates that the server has more data available. The value is opaque and may be used to issue another request to the endpoint that served this list to retrieve the next set of available objects. Continuing a consistent list may not be possible if the server configuration has changed or more than a few minutes have passed. The resourceVersion field returned when using this continue value will be identical to the value in the first response, unless you have received this token from an error message.
  metadata.remainingItemCount
    integer    remainingItemCount is the number of subsequent items in the list which are not included in this list response. If the list request contained label or field selectors, then the number of remaining items is unknown and the field will be left unset and omitted during serialization. If the list is complete (either because it is not chunking or because this is the last chunk), then there are no more remaining items and this field will be left unset and omitted during serialization. Servers older than v1.15 do not set this field. The intended use of the remainingItemCount is *estimating* the size of a collection. Clients should not rely on the remainingItemCount to be set or to be exact.
  metadata.resourceVersion
    string    String that identifies the server's internal version of this object that can be used by clients to determine when objects have changed. Value must be treated as opaque by clients and passed unmodified back to the server. Populated by the system. Read-only. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#concurrency-control-and-consistency
  metadata.selfLink
    string    Deprecated: selfLink is a legacy read-only field that is no longer populated by the system.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "cci/v2",
  "items": [
    {
      "metadata": {
        "annotations": {
          "tenant.cci.io/tenant-id": "08a2*************************c03"
        },
        "creationTimestamp": "2025-03-15T03:54:02Z",
        "finalizers": [
          "imagesnapshot.kubernetes.io/imagesnapshot-finalizer"
        ],
        "labels": {
          "sys_enterprise_project_id": "0",
          "tenant.cci.io/tenant-id": "08a2*************************c03",
          "tenant.kubernetes.io/domain-id": "08a*************************ee60",
          "tenant.kubernetes.io/project-id": "08a2*************************c03"
        },
        "name": "test-imagesnapshot",
        "resourceVersion": "914817489",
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
        "images": [
          {
            "digest": "sha256:dfe32420dd8c6c338018a6f4c11a03c14ebaec64e4bfecf68418b2160bd06c90",
            "image": "docker.io/library/nginx:stable-alpine-perl",
            "sizeBytes": 17108895
          }
        ],
        "phase": "Available",
        "snapshotID": "b679ac41-4dcc-4afe-9707-314c7671ba2f",
        "snapshotName": "cci-imagesnapshot-08a2c8ef8d80d4152ff8c001d0281c03/test-imagesnapshot"
      }
    }
  ],
  "kind": "ImageSnapshotList",
  "metadata": {
    "resourceVersion": "941442135"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
