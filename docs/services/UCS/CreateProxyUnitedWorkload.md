# CreateProxyUnitedWorkload

创建联邦工作负载

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`POST /v1/clustergroups/{{clustergroupid}}/unitedworkload`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --clustergroupid
    required    string    path    容器舰队id
  --apiVersion
    optional    string    body    API版本
  --kind
    optional    string    body    资源类型，有以下取值：
    - Deployment：用于管理无状态应用
    - Service：实现服务发现和负载均衡
    - Ingress：管理对集群内服务的外部 HTTP/HTTPS 访问
    - ConfigMap：用于存储非敏感的配置数据
    - Secret：用于存储敏感信息
    - Job：用于运行一次性任务的资源
    - StatefulSet：用于管理有状态应用
    - DaemonSet：用于在每个节点上运行一个 Pod 的资源
    - PersistentVolumeClaim：用于向集群申请并使用持久化存储资源的声明
  --metadata.annotations.{*}
    optional    string    body    注解
  --metadata.creationTimestamp
    optional    string    body    创建时间
  --metadata.generateName
    optional    string    body    当未提供name时，服务器使用的前缀来生成唯一名称
  --metadata.generation
    optional    string    body    资源期望状态的代数
  --metadata.labels.{*}
    optional    string    body    标签
  --metadata.managedFields.[N].apiVersion
    optional    string    body    该管理者定义字段时所依据的资源 API 版本
  --metadata.managedFields.[N].fieldsType
    optional    string    body    固定为 "FieldsV1"，标记字段结构格式
  --metadata.managedFields.[N].fieldsV1
    optional    object    body    用于存储实际被管理的字段信息
  --metadata.managedFields.[N].manager
    optional    string    body    管理者的名称
  --metadata.managedFields.[N].operation
    optional    string    body    记录导致此条目创建的操作类型，只能是 Apply 或 Update 两种操作类型
  --metadata.managedFields.[N].time
    optional    string    body    此管理条目被创建或最后一次更新的时间戳
  --metadata.name
    optional    string    body    资源名称
  --metadata.namespace
    optional    string    body    命名空间
  --metadata.ownerReferences.[N].apiVersion
    optional    string    body    标识引用对象的API版本
  --metadata.ownerReferences.[N].blockOwnerDeletion
    optional    boolean    body    当为true且拥有者有名为"foregroundDeletion"的finalizer 时，会阻止拥有者被删除，直到这个引用被移除
  --metadata.ownerReferences.[N].controller
    optional    boolean    body    如果为true，表示该引用指向管理该资源的控制器
  --metadata.ownerReferences.[N].kind
    optional    string    body    引用对象的类型
  --metadata.ownerReferences.[N].name
    optional    string    body    引用对象的名称
  --metadata.ownerReferences.[N].uid
    optional    string    body    引用对象的uid
  --metadata.resourceVersion
    optional    string    body    资源内部版本
  --metadata.uid
    optional    string    body    资源ID
  --metadata.updateTimestamp
    optional    string    body    更新时间
  --overridePolicy.apiVersion
    optional    string    body    API版本
  --overridePolicy.kind
    optional    string    body    API类型，固定值“OverridePolicy”
  --overridePolicy.spec.overriders
    optional    object    body    将应用于资源的覆盖规则
  --overridePolicy.spec.resourceSelectors.[N].apiVersion
    optional    string    body    目标资源的API版本
  --overridePolicy.spec.resourceSelectors.[N].kind
    optional    string    body    目标资源的类型
  --overridePolicy.spec.resourceSelectors.[N].name
    optional    string    body    目标资源所在命名空间
  --overridePolicy.spec.resourceSelectors.[N].namespace
    optional    string    body    目标资源的名称
  --propagationPolicy.apiVersion
    optional    string    body    API版本
  --propagationPolicy.kind
    optional    string    body    API类型，固定值“PropagationPolicy”
  --propagationPolicy.metadata.annotations.{*}
    optional    string    body    注解
  --propagationPolicy.metadata.creationTimestamp
    optional    string    body    创建时间
  --propagationPolicy.metadata.generateName
    optional    string    body    当未提供name时，服务器使用的前缀来生成唯一名称
  --propagationPolicy.metadata.generation
    optional    string    body    资源期望状态的代数
  --propagationPolicy.metadata.labels.{*}
    optional    string    body    标签
  --propagationPolicy.metadata.managedFields.[N].apiVersion
    optional    string    body    该管理者定义字段时所依据的资源 API 版本
  --propagationPolicy.metadata.managedFields.[N].fieldsType
    optional    string    body    固定为 "FieldsV1"，标记字段结构格式
  --propagationPolicy.metadata.managedFields.[N].fieldsV1
    optional    object    body    用于存储实际被管理的字段信息
  --propagationPolicy.metadata.managedFields.[N].manager
    optional    string    body    管理者的名称
  --propagationPolicy.metadata.managedFields.[N].operation
    optional    string    body    记录导致此条目创建的操作类型，只能是 Apply 或 Update 两种操作类型
  --propagationPolicy.metadata.managedFields.[N].time
    optional    string    body    此管理条目被创建或最后一次更新的时间戳
  --propagationPolicy.metadata.name
    optional    string    body    资源名称
  --propagationPolicy.metadata.namespace
    optional    string    body    命名空间
  --propagationPolicy.metadata.ownerReferences.[N].apiVersion
    optional    string    body    标识引用对象的API版本
  --propagationPolicy.metadata.ownerReferences.[N].blockOwnerDeletion
    optional    boolean    body    当为true且拥有者有名为"foregroundDeletion"的finalizer 时，会阻止拥有者被删除，直到这个引用被移除
  --propagationPolicy.metadata.ownerReferences.[N].controller
    optional    boolean    body    如果为true，表示该引用指向管理该资源的控制器
  --propagationPolicy.metadata.ownerReferences.[N].kind
    optional    string    body    引用对象的类型
  --propagationPolicy.metadata.ownerReferences.[N].name
    optional    string    body    引用对象的名称
  --propagationPolicy.metadata.ownerReferences.[N].uid
    optional    string    body    引用对象的uid
  --propagationPolicy.metadata.resourceVersion
    optional    string    body    资源内部版本
  --propagationPolicy.metadata.uid
    optional    string    body    资源ID
  --propagationPolicy.metadata.updateTimestamp
    optional    string    body    更新时间
  --propagationPolicy.spec.placement.clusterAffinity.clusterNames.[N]
    optional    array<string>    body    指定要选择的集群名称列表
  --propagationPolicy.spec.placement.clusterAffinity.exclude.[N]
    optional    array<string>    body    指定要排除的集群名称列表
  --propagationPolicy.spec.placement.clusterTolerations.[N].effect
    optional    string    body    指定要匹配的污点效果，可选值为 NoSchedule、PreferNoSchedule或NoExecute，如果为空，表示匹配所有效果
  --propagationPolicy.spec.placement.clusterTolerations.[N].key
    optional    string    body    表示要容忍的污点键名
  --propagationPolicy.spec.placement.clusterTolerations.[N].operator
    optional    string    body    定义Key与Value之间的关系，可选值为Exists或Equal，默认为Equal
  --propagationPolicy.spec.placement.clusterTolerations.[N].tolerationSeconds
    optional    integer    body    仅对NoExecute效果有效，表示Pod能容忍污点的时间
  --propagationPolicy.spec.placement.clusterTolerations.[N].value
    optional    string    body    表示要匹配的污点值，当Operator为Exists时，Value应为空
  --propagationPolicy.spec.placement.replicaScheduling
    optional    object    body    定义如何在成员集群间分配副本
  --propagationPolicy.spec.priority
    optional    integer    body    策略的优先级，默认值为0
  --propagationPolicy.spec.propagateDeps
    optional    boolean    body    是否自动传播引用的资源
  --propagationPolicy.spec.resourceSelectors.[N].apiVersion
    optional    string    body    目标资源的API版本
  --propagationPolicy.spec.resourceSelectors.[N].kind
    optional    string    body    目标资源的类型
  --propagationPolicy.spec.resourceSelectors.[N].name
    optional    string    body    目标资源所在命名空间
  --propagationPolicy.spec.resourceSelectors.[N].namespace
    optional    string    body    目标资源的名称
  --propagationPolicy.spec.schedulerName
    optional    string    body    调度器名称，默认值为“default-scheduler”
  --resourceBinding.apiVersion
    optional    string    body    API版本
  --resourceBinding.kind
    optional    string    body    API类型，固定值“ResourceBinding”
  --resourceBinding.metadata.annotations.{*}
    optional    string    body    注解
  --resourceBinding.metadata.creationTimestamp
    optional    string    body    创建时间
  --resourceBinding.metadata.generateName
    optional    string    body    当未提供name时，服务器使用的前缀来生成唯一名称
  --resourceBinding.metadata.generation
    optional    string    body    资源期望状态的代数
  --resourceBinding.metadata.labels.{*}
    optional    string    body    标签
  --resourceBinding.metadata.managedFields.[N].apiVersion
    optional    string    body    该管理者定义字段时所依据的资源 API 版本
  --resourceBinding.metadata.managedFields.[N].fieldsType
    optional    string    body    固定为 "FieldsV1"，标记字段结构格式
  --resourceBinding.metadata.managedFields.[N].fieldsV1
    optional    object    body    用于存储实际被管理的字段信息
  --resourceBinding.metadata.managedFields.[N].manager
    optional    string    body    管理者的名称
  --resourceBinding.metadata.managedFields.[N].operation
    optional    string    body    记录导致此条目创建的操作类型，只能是 Apply 或 Update 两种操作类型
  --resourceBinding.metadata.managedFields.[N].time
    optional    string    body    此管理条目被创建或最后一次更新的时间戳
  --resourceBinding.metadata.name
    optional    string    body    资源名称
  --resourceBinding.metadata.namespace
    optional    string    body    命名空间
  --resourceBinding.metadata.ownerReferences.[N].apiVersion
    optional    string    body    标识引用对象的API版本
  --resourceBinding.metadata.ownerReferences.[N].blockOwnerDeletion
    optional    boolean    body    当为true且拥有者有名为"foregroundDeletion"的finalizer 时，会阻止拥有者被删除，直到这个引用被移除
  --resourceBinding.metadata.ownerReferences.[N].controller
    optional    boolean    body    如果为true，表示该引用指向管理该资源的控制器
  --resourceBinding.metadata.ownerReferences.[N].kind
    optional    string    body    引用对象的类型
  --resourceBinding.metadata.ownerReferences.[N].name
    optional    string    body    引用对象的名称
  --resourceBinding.metadata.ownerReferences.[N].uid
    optional    string    body    引用对象的uid
  --resourceBinding.metadata.resourceVersion
    optional    string    body    资源内部版本
  --resourceBinding.metadata.uid
    optional    string    body    资源ID
  --resourceBinding.metadata.updateTimestamp
    optional    string    body    更新时间
  --resourceBinding.spec.clusters.[N].name
    optional    string    body    目标集群名称
  --resourceBinding.spec.clusters.[N].replicas
    optional    string    body    在该集群创建的副本数
  --resourceBinding.spec.placement.clusterAffinity.clusterNames.[N]
    optional    array<string>    body    指定要选择的集群名称列表
  --resourceBinding.spec.placement.clusterAffinity.exclude.[N]
    optional    array<string>    body    指定要排除的集群名称列表
  --resourceBinding.spec.placement.clusterTolerations.[N].effect
    optional    string    body    指定要匹配的污点效果，可选值为 NoSchedule、PreferNoSchedule或NoExecute，如果为空，表示匹配所有效果
  --resourceBinding.spec.placement.clusterTolerations.[N].key
    optional    string    body    表示要容忍的污点键名
  --resourceBinding.spec.placement.clusterTolerations.[N].operator
    optional    string    body    定义Key与Value之间的关系，可选值为Exists或Equal，默认为Equal
  --resourceBinding.spec.placement.clusterTolerations.[N].tolerationSeconds
    optional    integer    body    仅对NoExecute效果有效，表示Pod能容忍污点的时间
  --resourceBinding.spec.placement.clusterTolerations.[N].value
    optional    string    body    表示要匹配的污点值，当Operator为Exists时，Value应为空
  --resourceBinding.spec.placement.replicaScheduling
    optional    object    body    定义如何在成员集群间分配副本
  --resourceBinding.spec.propagateDeps
    optional    boolean    body    是否自动传播相关资源
  --resourceBinding.spec.replicaRequirements
    optional    object    body    定义每个副本的需求
  --resourceBinding.spec.replicas
    optional    integer    body    要创建的副本数量
  --resourceBinding.spec.resource
    optional    object    body    要传播的Kubernetes资源引用
  --resourceBinding.status.conditions.[N].lastTransitionTime
    optional    string    body    上次状态更新的时间
  --resourceBinding.status.conditions.[N].message
    optional    string    body    状态信息
  --resourceBinding.status.conditions.[N].observedgeneration
    optional    integer    body    状态对象的版本
  --resourceBinding.status.conditions.[N].reason
    optional    string    body    状态原因
  --resourceBinding.status.conditions.[N].status
    optional    string    body    状态
  --resourceBinding.status.conditions.[N].type
    optional    string    body    状态类型
  --resourceBinding.status.schedulerObservedGeneration
    optional    integer    body    记录调度器当前观察到的资源生成版本代数
  --template
    optional    object    body    要部署的应用模板
```

## 请求示例

1. 执行 `hcloud UCS CreateProxyUnitedWorkload --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud UCS CreateProxyUnitedWorkload --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "apiVersion": "value",
    "kind": "value",
    "metadata": {
      "annotations": {
        "{*}": "value"
      },
      "creationTimestamp": "value",
      "generateName": "value",
      "generation": "value",
      "labels": {
        "{*}": "value"
      },
      "managedFields": [
        {
          "apiVersion": "value",
          "fieldsType": "value",
          "fieldsV1": "value",
          "manager": "value",
          "operation": "value",
          "time": "value"
        }
      ],
      "name": "value",
      "namespace": "value",
      "ownerReferences": [
        {
          "apiVersion": "value",
          "blockOwnerDeletion": true,
          "controller": true,
          "kind": "value",
          "name": "value",
          "uid": "value"
        }
      ],
      "resourceVersion": "value",
      "uid": "value",
      "updateTimestamp": "value"
    },
    "overridePolicy": {
      "apiVersion": "value",
      "kind": "value",
      "spec": {
        "overriders": "value",
        "resourceSelectors": [
          {
            "apiVersion": "value",
            "kind": "value",
            "name": "value",
            "namespace": "value"
          }
        ]
      }
    },
    "propagationPolicy": {
      "apiVersion": "value",
      "kind": "value",
      "metadata": {
        "annotations": {
          "{*}": "value"
        },
        "creationTimestamp": "value",
        "generateName": "value",
        "generation": "value",
        "labels": {
          "{*}": "value"
        },
        "managedFields": [
          {
            "apiVersion": "value",
            "fieldsType": "value",
            "fieldsV1": "value",
            "manager": "value",
            "operation": "value",
            "time": "value"
          }
        ],
        "name": "value",
        "namespace": "value",
        "ownerReferences": [
          {
            "apiVersion": "value",
            "blockOwnerDeletion": true,
            "controller": true,
            "kind": "value",
            "name": "value",
            "uid": "value"
          }
        ],
        "resourceVersion": "value",
        "uid": "value",
        "updateTimestamp": "value"
      },
      "spec": {
        "placement": {
          "clusterAffinity": {
            "clusterNames": [
              {}
            ],
            "exclude": [
              {}
            ]
          },
          "clusterTolerations": [
            {
              "effect": "value",
              "key": "value",
              "operator": "value",
              "tolerationSeconds": 1,
              "value": "value"
            }
          ],
          "replicaScheduling": "value"
        },
        "priority": 1,
        "propagateDeps": true,
        "resourceSelectors": [
          {
            "apiVersion": "value",
            "kind": "value",
            "name": "value",
            "namespace": "value"
          }
        ],
        "schedulerName": "value"
      }
    },
    "resourceBinding": {
      "apiVersion": "value",
      "kind": "value",
      "metadata": {
        "annotations": {
          "{*}": "value"
        },
        "creationTimestamp": "value",
        "generateName": "value",
        "generation": "value",
        "labels": {
          "{*}": "value"
        },
        "managedFields": [
          {
            "apiVersion": "value",
            "fieldsType": "value",
            "fieldsV1": "value",
            "manager": "value",
            "operation": "value",
            "time": "value"
          }
        ],
        "name": "value",
        "namespace": "value",
        "ownerReferences": [
          {
            "apiVersion": "value",
            "blockOwnerDeletion": true,
            "controller": true,
            "kind": "value",
            "name": "value",
            "uid": "value"
          }
        ],
        "resourceVersion": "value",
        "uid": "value",
        "updateTimestamp": "value"
      },
      "spec": {
        "clusters": [
          {
            "name": "value",
            "replicas": "value"
          }
        ],
        "placement": {
          "clusterAffinity": {
            "clusterNames": [
              {}
            ],
            "exclude": [
              {}
            ]
          },
          "clusterTolerations": [
            {
              "effect": "value",
              "key": "value",
              "operator": "value",
              "tolerationSeconds": 1,
              "value": "value"
            }
          ],
          "replicaScheduling": "value"
        },
        "propagateDeps": true,
        "replicaRequirements": "value",
        "replicas": 1,
        "resource": "value"
      },
      "status": {
        "conditions": [
          {
            "lastTransitionTime": "value",
            "message": "value",
            "observedgeneration": 1,
            "reason": "value",
            "status": "value",
            "type": "value"
          }
        ],
        "schedulerObservedGeneration": 1
      }
    },
    "template": "value"
  },
  "path": {
    "clustergroupid": "value"
  }
}
```

```bash
hcloud UCS CreateProxyUnitedWorkload --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
