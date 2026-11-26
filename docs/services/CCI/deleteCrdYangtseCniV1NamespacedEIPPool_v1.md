# deleteCrdYangtseCniV1NamespacedEIPPool

删除指定的EIPPool。

- 云服务：CCI（CCI）
- 接口版本：v1
- 请求方式：`DELETE /apis/crd.yangtse.cni/v1/namespaces/{{namespace}}/eippools/{{name}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --name
    required    string    path    name of the EIPPool
  --namespace
    required    string    path    object name and auth scope, such as for teams and projects
  --dryRun
    optional    string    query    When present, indicates that modifications should not be persisted. An invalid or unrecognized dryRun directive will result in an error response and no further processing of the request. Valid values are: - All: all dry run stages will be processed
  --gracePeriodSeconds
    optional    integer    query    The duration in seconds before the object should be deleted. Value must be non-negative integer. The value zero indicates delete immediately. If this value is nil, the default grace period for the specified type will be used. Defaults to a per object value if not specified. zero means delete immediately.
  --orphanDependents
    optional    boolean    query    Deprecated: please use the PropagationPolicy, this field will be deprecated in 1.7. Should the dependent objects be orphaned. If true/false, the "orphan" finalizer will be added to/removed from the object's finalizers list. Either this field or PropagationPolicy may be set, but not both.
  --pretty
    optional    string    query    If 'true', then the output is pretty printed.
  --propagationPolicy
    optional    string    query    Whether and how garbage collection will be performed. Either this field or OrphanDependents may be set, but not both. The default policy is decided by the existing finalizer set in the metadata.finalizers and the resource-specific default policy. Acceptable values are: 'Orphan' - orphan the dependents; 'Background' - allow the garbage collector to delete the dependents in the background; 'Foreground' - a cascading policy that deletes all dependents in the foreground.
  --apiVersion
    optional    string    body    APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources
  --dryRun.[N]
    optional    array<string>    body    When present, indicates that modifications should not be persisted. An invalid or unrecognized dryRun directive will result in an error response and no further processing of the request. Valid values are: - All: all dry run stages will be processed
  --gracePeriodSeconds
    optional    integer    body    The duration in seconds before the object should be deleted. Value must be non-negative integer. The value zero indicates delete immediately. If this value is nil, the default grace period for the specified type will be used. Defaults to a per object value if not specified. zero means delete immediately.
  --kind
    optional    string    body    Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  --orphanDependents
    optional    boolean    body    Deprecated: please use the PropagationPolicy, this field will be deprecated in 1.7. Should the dependent objects be orphaned. If true/false, the "orphan" finalizer will be added to/removed from the object's finalizers list. Either this field or PropagationPolicy may be set, but not both.
  --preconditions.resourceVersion
    optional    string    body    Specifies the target ResourceVersion
  --preconditions.uid
    optional    string    body    Specifies the target UID.
  --propagationPolicy
    optional    string    body    Whether and how garbage collection will be performed. Either this field or OrphanDependents may be set, but not both. The default policy is decided by the existing finalizer set in the metadata.finalizers and the resource-specific default policy. Acceptable values are: 'Orphan' - orphan the dependents; 'Background' - allow the garbage collector to delete the dependents in the background; 'Foreground' - a cascading policy that deletes all dependents in the foreground.
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CCI deleteCrdYangtseCniV1NamespacedEIPPool/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCI deleteCrdYangtseCniV1NamespacedEIPPool/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "apiVersion": "string",
    "dryRun": [
      {}
    ],
    "gracePeriodSeconds": 0,
    "kind": "string",
    "orphanDependents": true,
    "preconditions": {
      "resourceVersion": "string",
      "uid": "string"
    },
    "propagationPolicy": "string"
  },
  "path": {
    "name": "value",
    "namespace": "value"
  },
  "query": {
    "dryRun": "value",
    "gracePeriodSeconds": 1,
    "orphanDependents": true,
    "pretty": "value",
    "propagationPolicy": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CCI deleteCrdYangtseCniV1NamespacedEIPPool/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  apiVersion
    string    APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources
  code
    integer    Suggested HTTP return code for this status, 0 if not set.
  details.causes.[N].field
    string    The field of the resource that has caused this error, as named by its JSON serialization. May include dot and postfix notation for nested attributes. Arrays are zero-indexed.  Fields may appear more than once in an array of causes due to fields having multiple errors. Optional.
    
    Examples:
      "name" - the field "name" on the current resource
      "items[0].name" - the field "name" on the first array entry in "items"
  details.causes.[N].message
    string    A human-readable description of the cause of the error.  This field may be presented as-is to a reader.
  details.causes.[N].reason
    string    A machine-readable description of the cause of the error. If this value is empty there is no information available.
  details.group
    string    The group attribute of the resource associated with the status StatusReason.
  details.kind
    string    The kind attribute of the resource associated with the status StatusReason. On some operations may differ from the requested resource Kind. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  details.name
    string    The name attribute of the resource associated with the status StatusReason (when there is a single name which can be described).
  details.retryAfterSeconds
    integer    If specified, the time in seconds before the operation should be retried. Some errors may indicate the client must take an alternate action - for those errors this field may indicate how long to wait before taking the alternate action.
  details.uid
    string    UID of the resource. (when there is a single resource which can be described). More info: http://kubernetes.io/docs/user-guide/identifiers#uids
  kind
    string    Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  message
    string    A human-readable description of the status of this operation.
  metadata.continue
    string    continue may be set if the user set a limit on the number of items returned, and indicates that the server has more data available. The value is opaque and may be used to issue another request to the endpoint that served this list to retrieve the next set of available objects. Continuing a consistent list may not be possible if the server configuration has changed or more than a few minutes have passed. The resourceVersion field returned when using this continue value will be identical to the value in the first response, unless you have received this token from an error message.
  metadata.remainingItemCount
    integer    remainingItemCount is the number of subsequent items in the list which are not included in this list response. If the list request contained label or field selectors, then the number of remaining items is unknown and the field will be left unset and omitted during serialization. If the list is complete (either because it is not chunking or because this is the last chunk), then there are no more remaining items and this field will be left unset and omitted during serialization. Servers older than v1.15 do not set this field. The intended use of the remainingItemCount is *estimating* the size of a collection. Clients should not rely on the remainingItemCount to be set or to be exact.
  metadata.resourceVersion
    string    String that identifies the server's internal version of this object that can be used by clients to determine when objects have changed. Value must be treated as opaque by clients and passed unmodified back to the server. Populated by the system. Read-only. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#concurrency-control-and-consistency
  metadata.selfLink
    string    selfLink is a URL representing this object. Populated by the system. Read-only.
    
    DEPRECATED Kubernetes will stop propagating this field in 1.20 release and the field is planned to be removed in 1.21 release.
  reason
    string    A machine-readable description of why this operation is in the "Failure" status. If this value is empty there is no information available. A Reason clarifies an HTTP status code but does not override it.
  status
    string    Status of the operation. One of: "Success" or "Failure". More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#spec-and-status
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apiVersion": "crd.yangtse.cni/v1",
  "kind": "EIPPool",
  "metadata": {
    "creationTimestamp": "2022-09-07T01:22:50Z",
    "deletionGracePeriodSeconds": 0,
    "deletionTimestamp": "2022-09-07T01:22:59Z",
    "finalizers": [
      "yangtse.io/eip-pool"
    ],
    "generation": 1,
    "name": "eippool-test",
    "namespace": "namespace-test",
    "resourceVersion": "42396258",
    "selfLink": "/apis/crd.yangtse.cni/v1/namespaces/namespace-test/eippools/eippool-test",
    "uid": "e4dc5432-1d9b-4fcb-8840-ee445b6511ae"
  },
  "spec": {
    "amount": 1,
    "eipAttributes": {
      "bandwidth": {
        "chargeMode": "bandwidth",
        "name": "eip-test",
        "shareType": "PER",
        "size": 5
      },
      "ipVersion": 4,
      "networkType": "5_g-vm"
    }
  },
  "status": {
    "eips": [
      {
        "alias": "eip-test",
        "bandWidthChargeMode": "bandwidth",
        "bandwidthShareType": "PER",
        "bandwidthSize": 5,
        "id": "034a0bae-81f7-46f4-b933-3273adc32b54",
        "ipv4": "100.85.221.2",
        "networkType": "5_g-vm",
        "status": "DOWN"
      }
    ],
    "usage": "0/1"
  }
}
```
### 成功响应示例（HTTP 202）

```json
{
  "apiVersion": "string",
  "code": 0,
  "details": {
    "causes": [
      {
        "field": "string",
        "message": "string",
        "reason": "string"
      }
    ],
    "group": "string",
    "kind": "string",
    "name": "string",
    "retryAfterSeconds": 0,
    "uid": "string"
  },
  "kind": "string",
  "message": "string",
  "metadata": {
    "continue": "string",
    "remainingItemCount": 0,
    "resourceVersion": "string",
    "selfLink": "string"
  },
  "reason": "string",
  "status": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
