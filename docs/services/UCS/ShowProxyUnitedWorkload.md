# ShowProxyUnitedWorkload

查询联邦工作负载

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`GET /v1/clustergroups/{{clustergroupid}}/unitedworkload`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --clustergroupid
    required    string    path    容器舰队id
  --kind
    required    string    query    工作负载的类型
  --name
    optional    string    query    工作负载的名称
  --namespace
    optional    string    query    命名空间
```

## 请求示例

1. 执行 `hcloud UCS ShowProxyUnitedWorkload --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud UCS ShowProxyUnitedWorkload --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "clustergroupid": "value"
  },
  "query": {
    "kind": "value",
    "name": "value",
    "namespace": "value"
  }
}
```

```bash
hcloud UCS ShowProxyUnitedWorkload --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  kind
    string    资源类型，有以下取值：
    - Deployment：用于管理无状态应用
    - Service：实现服务发现和负载均衡
    - Ingress：管理对集群内服务的外部 HTTP/HTTPS 访问
    - ConfigMap：用于存储非敏感的配置数据
    - Secret：用于存储敏感信息
    - Job：用于运行一次性任务的资源
    - StatefulSet：用于管理有状态应用
    - DaemonSet：用于在每个节点上运行一个 Pod 的资源
    - PersistentVolumeClaim：用于向集群申请并使用持久化存储资源的声明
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
  template
    object    要部署的应用模板
  propagationPolicy.kind
    string    API类型，固定值“PropagationPolicy”
  propagationPolicy.apiVersion
    string    API版本
  propagationPolicy.metadata.uid
    string    资源ID
  propagationPolicy.metadata.name
    string    资源名称
  propagationPolicy.metadata.generateName
    string    当未提供name时，服务器使用的前缀来生成唯一名称
  propagationPolicy.metadata.namespace
    string    命名空间
  propagationPolicy.metadata.labels.{*}
    string    标签
  propagationPolicy.metadata.annotations.{*}
    string    注解
  propagationPolicy.metadata.creationTimestamp
    string    创建时间
  propagationPolicy.metadata.updateTimestamp
    string    更新时间
  propagationPolicy.metadata.resourceVersion
    string    资源内部版本
  propagationPolicy.metadata.generation
    string    资源期望状态的代数
  propagationPolicy.metadata.managedFields.[N].manager
    string    管理者的名称
  propagationPolicy.metadata.managedFields.[N].operation
    string    记录导致此条目创建的操作类型，只能是 Apply 或 Update 两种操作类型
  propagationPolicy.metadata.managedFields.[N].apiVersion
    string    该管理者定义字段时所依据的资源 API 版本
  propagationPolicy.metadata.managedFields.[N].time
    string    此管理条目被创建或最后一次更新的时间戳
  propagationPolicy.metadata.managedFields.[N].fieldsType
    string    固定为 "FieldsV1"，标记字段结构格式
  propagationPolicy.metadata.managedFields.[N].fieldsV1
    object    用于存储实际被管理的字段信息
  propagationPolicy.metadata.ownerReferences.[N].apiVersion
    string    标识引用对象的API版本
  propagationPolicy.metadata.ownerReferences.[N].kind
    string    引用对象的类型
  propagationPolicy.metadata.ownerReferences.[N].name
    string    引用对象的名称
  propagationPolicy.metadata.ownerReferences.[N].uid
    string    引用对象的uid
  propagationPolicy.metadata.ownerReferences.[N].controller
    boolean    如果为true，表示该引用指向管理该资源的控制器
  propagationPolicy.metadata.ownerReferences.[N].blockOwnerDeletion
    boolean    当为true且拥有者有名为"foregroundDeletion"的finalizer 时，会阻止拥有者被删除，直到这个引用被移除
  propagationPolicy.spec.resourceSelectors.[N].apiVersion
    string    目标资源的API版本
  propagationPolicy.spec.resourceSelectors.[N].kind
    string    目标资源的类型
  propagationPolicy.spec.resourceSelectors.[N].namespace
    string    目标资源的名称
  propagationPolicy.spec.resourceSelectors.[N].name
    string    目标资源所在命名空间
  propagationPolicy.spec.propagateDeps
    boolean    是否自动传播引用的资源
  propagationPolicy.spec.placement.clusterAffinity.clusterNames.[N]
    array<string>    指定要选择的集群名称列表
  propagationPolicy.spec.placement.clusterAffinity.exclude.[N]
    array<string>    指定要排除的集群名称列表
  propagationPolicy.spec.placement.clusterTolerations.[N].key
    string    表示要容忍的污点键名
  propagationPolicy.spec.placement.clusterTolerations.[N].operator
    string    定义Key与Value之间的关系，可选值为Exists或Equal，默认为Equal
  propagationPolicy.spec.placement.clusterTolerations.[N].value
    string    表示要匹配的污点值，当Operator为Exists时，Value应为空
  propagationPolicy.spec.placement.clusterTolerations.[N].effect
    string    指定要匹配的污点效果，可选值为 NoSchedule、PreferNoSchedule或NoExecute，如果为空，表示匹配所有效果
  propagationPolicy.spec.placement.clusterTolerations.[N].tolerationSeconds
    integer    仅对NoExecute效果有效，表示Pod能容忍污点的时间
  propagationPolicy.spec.placement.replicaScheduling
    object    定义如何在成员集群间分配副本
  propagationPolicy.spec.priority
    integer    策略的优先级，默认值为0
  propagationPolicy.spec.schedulerName
    string    调度器名称，默认值为“default-scheduler”
  overridePolicy.kind
    string    API类型，固定值“OverridePolicy”
  overridePolicy.apiVersion
    string    API版本
  overridePolicy.spec.resourceSelectors.[N].apiVersion
    string    目标资源的API版本
  overridePolicy.spec.resourceSelectors.[N].kind
    string    目标资源的类型
  overridePolicy.spec.resourceSelectors.[N].namespace
    string    目标资源的名称
  overridePolicy.spec.resourceSelectors.[N].name
    string    目标资源所在命名空间
  overridePolicy.spec.overriders
    object    将应用于资源的覆盖规则
  resourceBinding.kind
    string    API类型，固定值“ResourceBinding”
  resourceBinding.apiVersion
    string    API版本
  resourceBinding.metadata.uid
    string    资源ID
  resourceBinding.metadata.name
    string    资源名称
  resourceBinding.metadata.generateName
    string    当未提供name时，服务器使用的前缀来生成唯一名称
  resourceBinding.metadata.namespace
    string    命名空间
  resourceBinding.metadata.labels.{*}
    string    标签
  resourceBinding.metadata.annotations.{*}
    string    注解
  resourceBinding.metadata.creationTimestamp
    string    创建时间
  resourceBinding.metadata.updateTimestamp
    string    更新时间
  resourceBinding.metadata.resourceVersion
    string    资源内部版本
  resourceBinding.metadata.generation
    string    资源期望状态的代数
  resourceBinding.metadata.managedFields.[N].manager
    string    管理者的名称
  resourceBinding.metadata.managedFields.[N].operation
    string    记录导致此条目创建的操作类型，只能是 Apply 或 Update 两种操作类型
  resourceBinding.metadata.managedFields.[N].apiVersion
    string    该管理者定义字段时所依据的资源 API 版本
  resourceBinding.metadata.managedFields.[N].time
    string    此管理条目被创建或最后一次更新的时间戳
  resourceBinding.metadata.managedFields.[N].fieldsType
    string    固定为 "FieldsV1"，标记字段结构格式
  resourceBinding.metadata.managedFields.[N].fieldsV1
    object    用于存储实际被管理的字段信息
  resourceBinding.metadata.ownerReferences.[N].apiVersion
    string    标识引用对象的API版本
  resourceBinding.metadata.ownerReferences.[N].kind
    string    引用对象的类型
  resourceBinding.metadata.ownerReferences.[N].name
    string    引用对象的名称
  resourceBinding.metadata.ownerReferences.[N].uid
    string    引用对象的uid
  resourceBinding.metadata.ownerReferences.[N].controller
    boolean    如果为true，表示该引用指向管理该资源的控制器
  resourceBinding.metadata.ownerReferences.[N].blockOwnerDeletion
    boolean    当为true且拥有者有名为"foregroundDeletion"的finalizer 时，会阻止拥有者被删除，直到这个引用被移除
  resourceBinding.spec.resource
    object    要传播的Kubernetes资源引用
  resourceBinding.spec.propagateDeps
    boolean    是否自动传播相关资源
  resourceBinding.spec.replicaRequirements
    object    定义每个副本的需求
  resourceBinding.spec.replicas
    integer    要创建的副本数量
  resourceBinding.spec.placement.clusterAffinity.clusterNames.[N]
    array<string>    指定要选择的集群名称列表
  resourceBinding.spec.placement.clusterAffinity.exclude.[N]
    array<string>    指定要排除的集群名称列表
  resourceBinding.spec.placement.clusterTolerations.[N].key
    string    表示要容忍的污点键名
  resourceBinding.spec.placement.clusterTolerations.[N].operator
    string    定义Key与Value之间的关系，可选值为Exists或Equal，默认为Equal
  resourceBinding.spec.placement.clusterTolerations.[N].value
    string    表示要匹配的污点值，当Operator为Exists时，Value应为空
  resourceBinding.spec.placement.clusterTolerations.[N].effect
    string    指定要匹配的污点效果，可选值为 NoSchedule、PreferNoSchedule或NoExecute，如果为空，表示匹配所有效果
  resourceBinding.spec.placement.clusterTolerations.[N].tolerationSeconds
    integer    仅对NoExecute效果有效，表示Pod能容忍污点的时间
  resourceBinding.spec.placement.replicaScheduling
    object    定义如何在成员集群间分配副本
  resourceBinding.spec.clusters.[N].name
    string    目标集群名称
  resourceBinding.spec.clusters.[N].replicas
    string    在该集群创建的副本数
  resourceBinding.status.schedulerObservedGeneration
    integer    记录调度器当前观察到的资源生成版本代数
  resourceBinding.status.conditions.[N].type
    string    状态类型
  resourceBinding.status.conditions.[N].status
    string    状态
  resourceBinding.status.conditions.[N].observedgeneration
    integer    状态对象的版本
  resourceBinding.status.conditions.[N].lastTransitionTime
    string    上次状态更新的时间
  resourceBinding.status.conditions.[N].reason
    string    状态原因
  resourceBinding.status.conditions.[N].message
    string    状态信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n\t\"kind\": \"Deployment\",\n\t\"apiVersion\": \"apps/v1\",\n\t\"metadata\": {\n\t\t\"name\": \"test1111111\",\n\t\t\"namespace\": \"default\",\n\t\t\"creationTimestamp\": null\n\t},\n\t\"template\": {},\n\t\"propagationPolicy\": {\n\t\t\"kind\": \"PropagationPolicy\",\n\t\t\"apiVersion\": \"policy.karmada.io/v1alpha1\",\n\t\t\"metadata\": {\n\t\t\t\"name\": \"test1111111-deployment\",\n\t\t\t\"namespace\": \"default\",\n\t\t\t\"uid\": \"ba1c3027-0084-4194-9cb9-e29adaf88712\",\n\t\t\t\"resourceVersion\": \"62874\",\n\t\t\t\"generation\": 2,\n\t\t\t\"creationTimestamp\": \"2025-10-30T13:03:02Z\",\n\t\t\t\"labels\": {\n\t\t\t\t\"propagationpolicy.karmada.io/permanent-id\": \"51b25f78-1c19-4e0b-82b2-93a7f92b01f8\"\n\t\t\t},\n\t\t\t\"finalizers\": [\n\t\t\t\t\"karmada.io/propagation-policy-controller\"\n\t\t\t]\n\t\t},\n\t\t\"spec\": {\n\t\t\t\"resourceSelectors\": [\n\t\t\t\t{\n\t\t\t\t\t\"apiVersion\": \"apps/v1\",\n\t\t\t\t\t\"kind\": \"Deployment\",\n\t\t\t\t\t\"namespace\": \"default\",\n\t\t\t\t\t\"name\": \"test1111111\"\n\t\t\t\t}\n\t\t\t],\n\t\t\t\"propagateDeps\": true,\n\t\t\t\"placement\": {\n\t\t\t\t\"clusterAffinity\": {\n\t\t\t\t\t\"clusterNames\": [\n\t\t\t\t\t\t\"test\"\n\t\t\t\t\t]\n\t\t\t\t},\n\t\t\t\t\"clusterTolerations\": [\n\t\t\t\t\t{\n\t\t\t\t\t\t\"key\": \"cluster.karmada.io/not-ready\",\n\t\t\t\t\t\t\"operator\": \"Exists\"\n\t\t\t\t\t}\n\t\t\t\t]\n\t\t\t},\n\t\t\t\"priority\": 0,\n\t\t\t\"schedulerName\": \"default-scheduler\"\n\t\t}\n\t},\n\t\"overridePolicy\": {\n\t\t\"kind\": \"OverridePolicy\",\n\t\t\"apiVersion\": \"policy.karmada.io/v1alpha1\",\n\t\t\"metadata\": {\n\t\t\t\"name\": \"test1111111-deployment\",\n\t\t\t\"namespace\": \"default\",\n\t\t\t\"uid\": \"9def0688-474c-4cb9-bdaa-55ddb689e76c\",\n\t\t\t\"resourceVersion\": \"60554\",\n\t\t\t\"generation\": 1,\n\t\t\t\"creationTimestamp\": \"2025-10-30T13:03:02Z\"\n\t\t},\n\t\t\"spec\": {\n\t\t\t\"resourceSelectors\": [\n\t\t\t\t{\n\t\t\t\t\t\"apiVersion\": \"apps/v1\",\n\t\t\t\t\t\"kind\": \"Deployment\",\n\t\t\t\t\t\"namespace\": \"default\",\n\t\t\t\t\t\"name\": \"test1111111\"\n\t\t\t\t}\n\t\t\t],\n\t\t\t\"overriders\": {}\n\t\t}\n\t},\n\t\"resourceBinding\": {\n\t\t\"kind\": \"ResourceBinding\",\n\t\t\"apiVersion\": \"work.karmada.io/v1alpha2\",\n\t\t\"metadata\": {\n\t\t\t\"name\": \"test1111111-deployment\",\n\t\t\t\"namespace\": \"default\",\n\t\t\t\"uid\": \"ae97e9db-3550-4ef8-b737-191ea87a7fa1\",\n\t\t\t\"resourceVersion\": \"86599\",\n\t\t\t\"generation\": 13,\n\t\t\t\"creationTimestamp\": \"2025-10-30T13:03:03Z\",\n\t\t\t\"labels\": {\n\t\t\t\t\"propagationpolicy.karmada.io/name\": \"test1111111-deployment\",\n\t\t\t\t\"propagationpolicy.karmada.io/namespace\": \"default\"\n\t\t\t},\n\t\t\t\"ownerReferences\": [\n\t\t\t\t{\n\t\t\t\t\t\"apiVersion\": \"apps/v1\",\n\t\t\t\t\t\"kind\": \"Deployment\",\n\t\t\t\t\t\"name\": \"test1111111\",\n\t\t\t\t\t\"uid\": \"84cffd49-f561-4214-afcd-e58dae2670bb\",\n\t\t\t\t\t\"controller\": true,\n\t\t\t\t\t\"blockOwnerDeletion\": true\n\t\t\t\t}\n\t\t\t],\n\t\t\t\"finalizers\": [\n\t\t\t\t\"karmada.io/binding-controller\",\n\t\t\t\t\"karmada.io/binding-dependencies-distributor\"\n\t\t\t],\n\t\t},\n\t\t\"spec\": {\n\t\t\t\"resource\": {\n\t\t\t\t\"apiVersion\": \"apps/v1\",\n\t\t\t\t\"kind\": \"Deployment\",\n\t\t\t\t\"namespace\": \"default\",\n\t\t\t\t\"name\": \"test1111111\",\n\t\t\t\t\"uid\": \"84cffd49-f561-4214-afcd-e58dae2670bb\",\n\t\t\t\t\"resourceVersion\": \"69362\"\n\t\t\t},\n\t\t\t\"propagateDeps\": true,\n\t\t\t\"replicaRequirements\": {},\n\t\t\t\"replicas\": 1,\n\t\t\t\"clusters\": [\n\t\t\t\t{\n\t\t\t\t\t\"name\": \"test\",\n\t\t\t\t\t\"replicas\": 1\n\t\t\t\t}\n\t\t\t],\n\t\t\t\"placement\": {\n\t\t\t\t\"clusterAffinity\": {\n\t\t\t\t\t\"clusterNames\": [\n\t\t\t\t\t\t\"test\"\n\t\t\t\t\t]\n\t\t\t\t}\n\t\t\t},\n\t\t\t\"schedulerName\": \"default-scheduler\"\n\t\t},\n\t\t\"status\": {\n\t\t\t\"schedulerObservedGeneration\": 13,\n\t\t\t\"conditions\": [\n\t\t\t\t{\n\t\t\t\t\t\"type\": \"FullyApplied\",\n\t\t\t\t\t\"status\": \"True\",\n\t\t\t\t\t\"lastTransitionTime\": \"2025-10-30T14:23:19Z\",\n\t\t\t\t\t\"reason\": \"FullyAppliedSuccess\",\n\t\t\t\t\t\"message\": \"All works have been successfully applied\"\n\t\t\t\t}\n\t\t\t]\n\t\t}\n\t}\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
