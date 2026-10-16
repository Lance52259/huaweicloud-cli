# ShowPolicyJob

获取指定策略实例相关任务

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`GET /v1/policy/jobs/{{jobid}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --jobid
    required    string    path    任务id
```

## 请求示例

```bash
hcloud UCS ShowPolicyJob --cli-profile=profileName --jobid=value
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
  spec.taskList.[N].kind
    string    API类型
  spec.taskList.[N].apiVersion
    string    API版本
  spec.taskList.[N].metadata.uid
    string    资源ID
  spec.taskList.[N].metadata.name
    string    资源名称
  spec.taskList.[N].metadata.generateName
    string    当未提供name时，服务器使用的前缀来生成唯一名称
  spec.taskList.[N].metadata.namespace
    string    命名空间
  spec.taskList.[N].metadata.labels.{*}
    string    标签
  spec.taskList.[N].metadata.annotations.{*}
    string    注解
  spec.taskList.[N].metadata.creationTimestamp
    string    创建时间
  spec.taskList.[N].metadata.updateTimestamp
    string    更新时间
  spec.taskList.[N].metadata.resourceVersion
    string    资源内部版本
  spec.taskList.[N].metadata.generation
    string    资源期望状态的代数
  spec.taskList.[N].metadata.managedFields.[N].manager
    string    管理者的名称
  spec.taskList.[N].metadata.managedFields.[N].operation
    string    记录导致此条目创建的操作类型，只能是 Apply 或 Update 两种操作类型
  spec.taskList.[N].metadata.managedFields.[N].apiVersion
    string    该管理者定义字段时所依据的资源 API 版本
  spec.taskList.[N].metadata.managedFields.[N].time
    string    此管理条目被创建或最后一次更新的时间戳
  spec.taskList.[N].metadata.managedFields.[N].fieldsType
    string    固定为 "FieldsV1"，标记字段结构格式
  spec.taskList.[N].metadata.managedFields.[N].fieldsV1
    object    用于存储实际被管理的字段信息
  spec.taskList.[N].metadata.ownerReferences.[N].apiVersion
    string    标识引用对象的API版本
  spec.taskList.[N].metadata.ownerReferences.[N].kind
    string    引用对象的类型
  spec.taskList.[N].metadata.ownerReferences.[N].name
    string    引用对象的名称
  spec.taskList.[N].metadata.ownerReferences.[N].uid
    string    引用对象的uid
  spec.taskList.[N].metadata.ownerReferences.[N].controller
    boolean    如果为true，表示该引用指向管理该资源的控制器
  spec.taskList.[N].metadata.ownerReferences.[N].blockOwnerDeletion
    boolean    当为true且拥有者有名为"foregroundDeletion"的finalizer 时，会阻止拥有者被删除，直到这个引用被移除
  spec.taskList.[N].spec.jobID
    string    所属job的ID
  spec.taskList.[N].spec.target
    string    执行目标
  spec.taskList.[N].spec.targetType
    string    执行目标类型
  spec.taskList.[N].spec.waitTimeOut
    integer    Task执行等待时间，单位：秒
  spec.taskList.[N].spec.type
    string    Task类别
  spec.taskList.[N].spec.runway
    string    执行方式：parallel和serial二选一
  spec.taskList.[N].status.status
    string    状态
  spec.taskList.[N].status.reason
    string    当前状态原因
  spec.taskList.[N].status.startTime
    string    开始时间
  spec.taskList.[N].status.finishTime
    string    结束时间
  spec.domainID
    string    用户的domainID
  spec.operation
    string    操作，create和retry二选一
  spec.waitTimeOut
    integer    Job等待时间，单位：秒
  spec.type
    string    Job类别
  spec.relatedObjects.{*}
    string    相关目标
  spec.extendParam.{*}
    object    额外参数
  status.status
    string    Job状态：
    - Running：运行中
    - TimedOut：运行超时
    - Succeeded：运行成功
    - Failed：运行失败
  status.reason
    string    原因
  status.startTime
    string    开始时间
  status.finishTime
    string    结束时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apiVersion": "job.workflow.io/v1alpha1",
  "kind": "job",
  "metadata": {
    "creationTimestamp": "2025-11-10 07:24:03.529155 +0000 UTC",
    "name": "UpdateConstraint_2ea2e874",
    "uid": "c7678551-1f7e-4699-9ea1-3baa2d32f552",
    "updateTimestamp": "2025-11-10 07:24:08.526889 +0000 UTC"
  },
  "spec": {
    "domainID": "05495693d180d3c90f9ec0171879f760",
    "extendParam": {
      "constraintID": "eb6e4196-1508-49d3-98a5-ee656d146c4f"
    },
    "operation": "create",
    "taskList": [
      {
        "apiVersion": "task.workflow.io/v1alpha1",
        "kind": "task",
        "metadata": {
          "creationTimestamp": "2025-11-10 07:24:03.536701 +0000 UTC",
          "name": "be72df63-7dfa-426d-acc9-6c426c4e979c",
          "uid": "b387d7e9-b99f-4914-acf6-cd666b7473aa",
          "updateTimestamp": "2025-11-10 07:24:08.513561 +0000 UTC"
        },
        "spec": {
          "jobID": "c7678551-1f7e-4699-9ea1-3baa2d32f552",
          "runway": "parallel",
          "target": "be72df63-7dfa-426d-acc9-6c426c4e979c",
          "targetType": "cluster",
          "type": "UpdateConstraint",
          "waitTimeOut": 3600
        },
        "status": {
          "finishTime": "2025-11-10T15:24:04.689462+08:00",
          "startTime": "2025-11-10T15:24:03.553733+08:00",
          "status": "Succeeded"
        }
      }
    ],
    "type": "UpdateConstraint",
    "waitTimeOut": 3600
  },
  "status": {
    "finishTime": "2025-11-10T15:24:08.524767+08:00",
    "startTime": "2025-11-10T15:24:03.540316+08:00",
    "status": "Succeeded"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
