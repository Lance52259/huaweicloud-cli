# getCoreV1APIResources

get available resources

- 云服务：CCI（CCI）
- 接口版本：v1
- 请求方式：`GET /api/v1`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud CCI getCoreV1APIResources/v1 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  apiVersion
    string    APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources
  groupVersion
    string    groupVersion is the group and version this APIResourceList is for.
  kind
    string    Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  resources.[N].categories.[N]
    array<string>    categories is a list of the grouped resources this resource belongs to (e.g. 'all')
  resources.[N].group
    string    group is the preferred group of the resource.  Empty implies the group of the containing resource list. For subresources, this may have a different value, for example: Scale".
  resources.[N].kind
    string    kind is the kind for the resource (e.g. 'Foo' is the kind for a resource 'foo')
  resources.[N].name
    string    name is the plural name of the resource.
  resources.[N].namespaced
    boolean    namespaced indicates if a resource is namespaced or not.
  resources.[N].shortNames.[N]
    array<string>    shortNames is a list of suggested short names of the resource.
  resources.[N].singularName
    string    singularName is the singular name of the resource.  This allows clients to handle plural and singular opaquely. The singularName is more correct for reporting status on a single item and both singular and plural are allowed from the kubectl CLI interface.
  resources.[N].storageVersionHash
    string    The hash value of the storage version, the version this resource is converted to when written to the data store. Value must be treated as opaque by clients. Only equality comparison on the value is valid. This is an alpha feature and may change or be removed in the future. The field is populated by the apiserver only if the StorageVersionHash feature gate is enabled. This field will remain optional even if it graduates.
  resources.[N].verbs.[N]
    array<string>    verbs is a list of supported kube verbs (this includes get, list, watch, create, update, patch, delete, deletecollection, and proxy)
  resources.[N].version
    string    version is the preferred version of the resource.  Empty implies the version of the containing resource list For subresources, this may have a different value, for example: v1 (while inside a v1beta1 version of the core resource's group)".
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "groupVersion": "v1",
  "kind": "APIResourceList",
  "resources": [
    {
      "kind": "ConfigMap",
      "name": "configmaps",
      "namespaced": true,
      "shortNames": [
        "cm"
      ],
      "singularName": "",
      "verbs": [
        "create",
        "delete",
        "deletecollection",
        "get",
        "list",
        "patch",
        "update",
        "watch"
      ]
    },
    {
      "kind": "Endpoints",
      "name": "endpoints",
      "namespaced": true,
      "shortNames": [
        "ep"
      ],
      "singularName": "",
      "verbs": [
        "create",
        "delete",
        "deletecollection",
        "get",
        "list",
        "patch",
        "update",
        "watch"
      ]
    },
    {
      "kind": "Event",
      "name": "events",
      "namespaced": true,
      "shortNames": [
        "ev"
      ],
      "singularName": "",
      "verbs": [
        "create",
        "delete",
        "deletecollection",
        "get",
        "list",
        "patch",
        "update",
        "watch"
      ]
    },
    {
      "kind": "Namespace",
      "name": "namespaces",
      "namespaced": false,
      "shortNames": [
        "ns"
      ],
      "singularName": "",
      "verbs": [
        "create",
        "delete",
        "get",
        "list",
        "patch",
        "update",
        "watch"
      ]
    },
    {
      "kind": "PersistentVolumeClaim",
      "name": "persistentvolumeclaims",
      "namespaced": true,
      "shortNames": [
        "pvc"
      ],
      "singularName": "",
      "verbs": [
        "create",
        "delete",
        "deletecollection",
        "get",
        "list",
        "patch",
        "update",
        "watch"
      ]
    },
    {
      "categories": [
        "all"
      ],
      "kind": "Pod",
      "name": "pods",
      "namespaced": true,
      "shortNames": [
        "po"
      ],
      "singularName": "",
      "verbs": [
        "create",
        "delete",
        "deletecollection",
        "get",
        "list",
        "patch",
        "update",
        "watch"
      ]
    },
    {
      "kind": "Pod",
      "name": "pods/exec",
      "namespaced": true,
      "singularName": "",
      "verbs": []
    },
    {
      "kind": "Pod",
      "name": "pods/log",
      "namespaced": true,
      "singularName": "",
      "verbs": [
        "get"
      ]
    },
    {
      "kind": "Pod",
      "name": "pods/status",
      "namespaced": true,
      "singularName": "",
      "verbs": [
        "get",
        "patch",
        "update"
      ]
    },
    {
      "kind": "ResourceQuota",
      "name": "resourcequotas",
      "namespaced": true,
      "shortNames": [
        "quota"
      ],
      "singularName": "",
      "verbs": [
        "create",
        "delete",
        "deletecollection",
        "get",
        "list",
        "patch",
        "update",
        "watch"
      ]
    },
    {
      "kind": "Secret",
      "name": "secrets",
      "namespaced": true,
      "singularName": "",
      "verbs": [
        "create",
        "delete",
        "deletecollection",
        "get",
        "list",
        "patch",
        "update",
        "watch"
      ]
    },
    {
      "categories": [
        "all"
      ],
      "kind": "Service",
      "name": "services",
      "namespaced": true,
      "shortNames": [
        "svc"
      ],
      "singularName": "",
      "verbs": [
        "create",
        "delete",
        "get",
        "list",
        "patch",
        "update",
        "watch"
      ]
    },
    {
      "kind": "Service",
      "name": "services/status",
      "namespaced": true,
      "singularName": "",
      "verbs": [
        "get",
        "patch",
        "update"
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
