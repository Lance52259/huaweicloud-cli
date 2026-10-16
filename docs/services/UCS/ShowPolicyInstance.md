# ShowPolicyInstance

获取指定策略实例

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`GET /v1/policyinstances/{{policyinstanceid}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --policyinstanceid
    required    string    path    策略实例id
```

## 请求示例

```bash
hcloud UCS ShowPolicyInstance --cli-profile=profileName --policyinstanceid=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  kind
    string    API类型
  apiVersion
    string    API版本
  metadata.uid
    string    资源ID
  metadata.name
    string    资源名称
  metadata.generateName
    string    当未提供name时，服务器使用的前缀来生成唯一名称
  metadata.namespace
    string    命名空间
  metadata.labels.{*}
    string    标签
  metadata.annotations.{*}
    string    注解
  metadata.creationTimestamp
    string    创建时间
  metadata.updateTimestamp
    string    更新时间
  metadata.resourceVersion
    string    资源内部版本
  metadata.generation
    string    资源期望状态的代数
  metadata.managedFields.[N].manager
    string    管理者的名称
  metadata.managedFields.[N].operation
    string    记录导致此条目创建的操作类型，只能是 Apply 或 Update 两种操作类型
  metadata.managedFields.[N].apiVersion
    string    该管理者定义字段时所依据的资源 API 版本
  metadata.managedFields.[N].time
    string    此管理条目被创建或最后一次更新的时间戳
  metadata.managedFields.[N].fieldsType
    string    固定为 "FieldsV1"，标记字段结构格式
  metadata.managedFields.[N].fieldsV1
    object    用于存储实际被管理的字段信息
  metadata.ownerReferences.[N].apiVersion
    string    标识引用对象的API版本
  metadata.ownerReferences.[N].kind
    string    引用对象的类型
  metadata.ownerReferences.[N].name
    string    引用对象的名称
  metadata.ownerReferences.[N].uid
    string    引用对象的uid
  metadata.ownerReferences.[N].controller
    boolean    如果为true，表示该引用指向管理该资源的控制器
  metadata.ownerReferences.[N].blockOwnerDeletion
    boolean    当为true且拥有者有名为"foregroundDeletion"的finalizer 时，会阻止拥有者被删除，直到这个引用被移除
  spec.constraint.kind
    string    API类型
  spec.constraint.apiVersion
    string    API版本
  spec.constraint.metadata.uid
    string    资源ID
  spec.constraint.metadata.name
    string    资源名称
  spec.constraint.metadata.generateName
    string    当未提供name时，服务器使用的前缀来生成唯一名称
  spec.constraint.metadata.namespace
    string    命名空间
  spec.constraint.metadata.labels.{*}
    string    标签
  spec.constraint.metadata.annotations.{*}
    string    注解
  spec.constraint.metadata.creationTimestamp
    string    创建时间
  spec.constraint.metadata.updateTimestamp
    string    更新时间
  spec.constraint.metadata.resourceVersion
    string    资源内部版本
  spec.constraint.metadata.generation
    string    资源期望状态的代数
  spec.constraint.metadata.managedFields.[N].manager
    string    管理者的名称
  spec.constraint.metadata.managedFields.[N].operation
    string    记录导致此条目创建的操作类型，只能是 Apply 或 Update 两种操作类型
  spec.constraint.metadata.managedFields.[N].apiVersion
    string    该管理者定义字段时所依据的资源 API 版本
  spec.constraint.metadata.managedFields.[N].time
    string    此管理条目被创建或最后一次更新的时间戳
  spec.constraint.metadata.managedFields.[N].fieldsType
    string    固定为 "FieldsV1"，标记字段结构格式
  spec.constraint.metadata.managedFields.[N].fieldsV1
    object    用于存储实际被管理的字段信息
  spec.constraint.metadata.ownerReferences.[N].apiVersion
    string    标识引用对象的API版本
  spec.constraint.metadata.ownerReferences.[N].kind
    string    引用对象的类型
  spec.constraint.metadata.ownerReferences.[N].name
    string    引用对象的名称
  spec.constraint.metadata.ownerReferences.[N].uid
    string    引用对象的uid
  spec.constraint.metadata.ownerReferences.[N].controller
    boolean    如果为true，表示该引用指向管理该资源的控制器
  spec.constraint.metadata.ownerReferences.[N].blockOwnerDeletion
    boolean    当为true且拥有者有名为"foregroundDeletion"的finalizer 时，会阻止拥有者被删除，直到这个引用被移除
  spec.constraint.spec.enforcementAction
    string    策略执行行为，当前支持warn和deny
  spec.constraint.spec.match.kinds.[N].apiGroups.[N]
    array<string>    资源所属的API组
  spec.constraint.spec.match.kinds.[N].kinds.[N]
    array<string>    资源类型
  spec.constraint.spec.match.namespaces.[N]
    array<string>    生效的命名空间
  spec.constraint.spec.parameters
    object    可变参数
  spec.constraintTemplateID
    string    约束模板ID
  spec.domainID
    string    用户的domainID
  spec.targetScope
    string    策略实例下发范围，当前cluster和fleet二选一
  spec.targetID
    string    策略实例下发对象，当前为clusterID或clustergroupID
  status.violations.[N].clusterID
    string    进行审计的集群ID
  status.violations.[N].auditTimestamp
    string    审计时间
  status.violations.[N].clusterViolations.[N].kind
    string    违规资源类型
  status.violations.[N].clusterViolations.[N].name
    string    违规资源名称
  status.violations.[N].clusterViolations.[N].namespace
    string    违规资源所在命名空间
  status.violations.[N].clusterViolations.[N].message
    string    详细违规信息
  status.violations.[N].clusterViolations.[N].enforcementAction
    string    审计行为
  status.violations.[N].clusterEvents.[N].firstTimestamp
    string    拦截事件首次发生时间
  status.violations.[N].clusterEvents.[N].resourceKind
    string    拦截事件资源类型
  status.violations.[N].clusterEvents.[N].resourceName
    string    拦截事件资源名称
  status.violations.[N].clusterEvents.[N].resourceNamespace
    string    拦截事件资源命名空间，如果没有则为空
  status.violations.[N].clusterEvents.[N].message
    string    拦截事件详细信息
  status.violations.[N].warnEvents.[N].firstTimestamp
    string    拦截事件首次发生时间
  status.violations.[N].warnEvents.[N].resourceKind
    string    拦截事件资源类型
  status.violations.[N].warnEvents.[N].resourceName
    string    拦截事件资源名称
  status.violations.[N].warnEvents.[N].resourceNamespace
    string    拦截事件资源命名空间，如果没有则为空
  status.violations.[N].warnEvents.[N].message
    string    拦截事件详细信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apiVersion": "constraints.gatekeeper.sh/v1beta1",
  "kind": "K8sPSPVolumeTypes",
  "metadata": {
    "creationTimestamp": "2024-01-15 02:28:26.986054 +0000 UTC",
    "name": "k8spspvolumetypes-lmjw9v",
    "uid": "c38ecd83-b34d-11ee-a9a6-0255ac10004d",
    "updateTimestamp": "2024-01-15 02:28:26.986054 +0000 UTC"
  },
  "spec": {
    "constraint": {
      "apiVersion": "constraints.gatekeeper.sh/v1beta1",
      "kind": "K8sPSPVolumeTypes",
      "metadata": {
        "name": "k8spspvolumetypes-lmjw9v"
      },
      "spec": {
        "enforcementAction": "deny",
        "match": {
          "kinds": [
            {
              "kinds": [
                "Pod"
              ]
            }
          ],
          "namespaces": [
            "default"
          ]
        },
        "parameters": {
          "volumes": [
            "22"
          ]
        }
      }
    },
    "constraintTemplateID": "26b13a89-cefa-11ed-9f2c-0255ac10003c",
    "domainID": "05495693d180d3c90f9ec0171879f760",
    "targetID": "9c819dca-9a81-11ee-b1ab-0255ac100040",
    "targetScope": "fleet"
  },
  "status": {}
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
