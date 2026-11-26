# listNamespacedConfigMaps

该API用于查询指定Namespace下所有ConfigMap的详细信息。

- 云服务：CCI（CCI）
- 接口版本：v2
- 请求方式：`GET /apis/cci/v2/namespaces/{{namespace}}/configmaps`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --namespace
    required    string    path    object name and auth scope, such as for teams and projects
```

## 请求示例

```bash
hcloud CCI listNamespacedConfigMaps/v2 --cli-profile=profileName --namespace=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  apiVersion
    string    APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources
  items.[N].apiVersion
    string    APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources
  items.[N].binaryData.{*}
    string    BinaryData contains the binary data. Each key must consist of alphanumeric characters, '-', '_' or '.'. BinaryData can contain byte sequences that are not in the UTF-8 range. The keys stored in BinaryData must not overlap with the ones in the Data field, this is enforced during validation process. Using this field will require 1.10+ apiserver and kubelet.
  items.[N].data.{*}
    string    Data contains the configuration data. Each key must consist of alphanumeric characters, '-', '_' or '.'. Values with non-UTF-8 byte sequences must use the BinaryData field. The keys stored in Data must not overlap with the keys in the BinaryData field, this is enforced during validation process.
  items.[N].immutable
    boolean    Immutable, if set to true, ensures that data stored in the ConfigMap cannot be updated (only object metadata can be modified). If not set to true, the field can be modified at any time. Defaulted to nil.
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

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apiVersion": "cci/v2",
  "items": [
    {
      "data": {
        "rootKey": "xxx",
        "sharedKey": "xxx"
      },
      "metadata": {
        "annotations": {
          "tenant.cci.io/tenant-id": "08a2*************************c03"
        },
        "creationTimestamp": "2026-07-03T08:16:04Z",
        "labels": {
          "sys_enterprise_project_id": "0",
          "tenant.cci.io/tenant-id": "08a2*************************c03",
          "tenant.kubernetes.io/domain-id": "08a*************************ee60",
          "tenant.kubernetes.io/project-id": "08a2*************************c03"
        },
        "name": "system-preset-aeskey",
        "namespace": "test",
        "resourceVersion": "744514125",
        "uid": "78f4c06a-0c6e-44e8-824e-aec8c26ba7f1"
      }
    },
    {
      "data": {
        "ca.crt": "-----BEGIN CERTIFICATE-----\n...\n-----END CERTIFICATE-----"
      },
      "metadata": {
        "annotations": {
          "description": "Contains a CA bundle that can be used to verify the kube-apiserver when using internal endpoints such as the internal service IP or kubernetes.default.svc. No other usage is guaranteed acro",
          "tenant.cci.io/tenant-id": "08a2*************************c03"
        },
        "creationTimestamp": "2026-08-18T08:30:05Z",
        "labels": {
          "sys_enterprise_project_id": "0",
          "tenant.cci.io/tenant-id": "08a2*************************c03",
          "tenant.kubernetes.io/domain-id": "08a*************************ee60",
          "tenant.kubernetes.io/project-id": "08a2*************************c03"
        },
        "name": "test",
        "namespace": "test",
        "resourceVersion": "767353692",
        "uid": "2238e40f-73aa-49c0-aff8-f3023868d761"
      }
    }
  ],
  "kind": "ConfigMapList",
  "metadata": {
    "resourceVersion": "767353868"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
