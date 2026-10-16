# ListPolicyJobs

获取策略实例任务列表

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`GET /v1/policy/jobs`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --kind
    optional    string    query    指定的任务类型，没有则使用默认值EnablePolicy
```

## 请求示例

```bash
hcloud UCS ListPolicyJobs --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  items.[N].kind
    string    API类型
  items.[N].apiVersion
    string    API版本
  items.[N].metadata.uid
    string    资源ID
  items.[N].metadata.name
    string    资源名称
  items.[N].metadata.generateName
    string    当未提供name时，服务器使用的前缀来生成唯一名称
  items.[N].metadata.namespace
    string    命名空间
  items.[N].metadata.labels.{*}
    string    标签
  items.[N].metadata.annotations.{*}
    string    注解
  items.[N].metadata.creationTimestamp
    string    创建时间
  items.[N].metadata.updateTimestamp
    string    更新时间
  items.[N].metadata.resourceVersion
    string    资源内部版本
  items.[N].metadata.generation
    string    资源期望状态的代数
  items.[N].metadata.managedFields.[N].manager
    string    管理者的名称
  items.[N].metadata.managedFields.[N].operation
    string    记录导致此条目创建的操作类型，只能是 Apply 或 Update 两种操作类型
  items.[N].metadata.managedFields.[N].apiVersion
    string    该管理者定义字段时所依据的资源 API 版本
  items.[N].metadata.managedFields.[N].time
    string    此管理条目被创建或最后一次更新的时间戳
  items.[N].metadata.managedFields.[N].fieldsType
    string    固定为 "FieldsV1"，标记字段结构格式
  items.[N].metadata.managedFields.[N].fieldsV1
    object    用于存储实际被管理的字段信息
  items.[N].metadata.ownerReferences.[N].apiVersion
    string    标识引用对象的API版本
  items.[N].metadata.ownerReferences.[N].kind
    string    引用对象的类型
  items.[N].metadata.ownerReferences.[N].name
    string    引用对象的名称
  items.[N].metadata.ownerReferences.[N].uid
    string    引用对象的uid
  items.[N].metadata.ownerReferences.[N].controller
    boolean    如果为true，表示该引用指向管理该资源的控制器
  items.[N].metadata.ownerReferences.[N].blockOwnerDeletion
    boolean    当为true且拥有者有名为"foregroundDeletion"的finalizer 时，会阻止拥有者被删除，直到这个引用被移除
  items.[N].spec.taskList.[N].kind
    string    API类型
  items.[N].spec.taskList.[N].apiVersion
    string    API版本
  items.[N].spec.taskList.[N].metadata.uid
    string    资源ID
  items.[N].spec.taskList.[N].metadata.name
    string    资源名称
  items.[N].spec.taskList.[N].metadata.generateName
    string    当未提供name时，服务器使用的前缀来生成唯一名称
  items.[N].spec.taskList.[N].metadata.namespace
    string    命名空间
  items.[N].spec.taskList.[N].metadata.labels.{*}
    string    标签
  items.[N].spec.taskList.[N].metadata.annotations.{*}
    string    注解
  items.[N].spec.taskList.[N].metadata.creationTimestamp
    string    创建时间
  items.[N].spec.taskList.[N].metadata.updateTimestamp
    string    更新时间
  items.[N].spec.taskList.[N].metadata.resourceVersion
    string    资源内部版本
  items.[N].spec.taskList.[N].metadata.generation
    string    资源期望状态的代数
  items.[N].spec.taskList.[N].metadata.managedFields.[N].manager
    string    管理者的名称
  items.[N].spec.taskList.[N].metadata.managedFields.[N].operation
    string    记录导致此条目创建的操作类型，只能是 Apply 或 Update 两种操作类型
  items.[N].spec.taskList.[N].metadata.managedFields.[N].apiVersion
    string    该管理者定义字段时所依据的资源 API 版本
  items.[N].spec.taskList.[N].metadata.managedFields.[N].time
    string    此管理条目被创建或最后一次更新的时间戳
  items.[N].spec.taskList.[N].metadata.managedFields.[N].fieldsType
    string    固定为 "FieldsV1"，标记字段结构格式
  items.[N].spec.taskList.[N].metadata.managedFields.[N].fieldsV1
    object    用于存储实际被管理的字段信息
  items.[N].spec.taskList.[N].metadata.ownerReferences.[N].apiVersion
    string    标识引用对象的API版本
  items.[N].spec.taskList.[N].metadata.ownerReferences.[N].kind
    string    引用对象的类型
  items.[N].spec.taskList.[N].metadata.ownerReferences.[N].name
    string    引用对象的名称
  items.[N].spec.taskList.[N].metadata.ownerReferences.[N].uid
    string    引用对象的uid
  items.[N].spec.taskList.[N].metadata.ownerReferences.[N].controller
    boolean    如果为true，表示该引用指向管理该资源的控制器
  items.[N].spec.taskList.[N].metadata.ownerReferences.[N].blockOwnerDeletion
    boolean    当为true且拥有者有名为"foregroundDeletion"的finalizer 时，会阻止拥有者被删除，直到这个引用被移除
  items.[N].spec.taskList.[N].spec.jobID
    string    所属job的ID
  items.[N].spec.taskList.[N].spec.target
    string    执行目标
  items.[N].spec.taskList.[N].spec.targetType
    string    执行目标类型
  items.[N].spec.taskList.[N].spec.waitTimeOut
    integer    Task执行等待时间，单位：秒
  items.[N].spec.taskList.[N].spec.type
    string    Task类别
  items.[N].spec.taskList.[N].spec.runway
    string    执行方式：parallel和serial二选一
  items.[N].spec.taskList.[N].status.status
    string    状态
  items.[N].spec.taskList.[N].status.reason
    string    当前状态原因
  items.[N].spec.taskList.[N].status.startTime
    string    开始时间
  items.[N].spec.taskList.[N].status.finishTime
    string    结束时间
  items.[N].spec.domainID
    string    用户的domainID
  items.[N].spec.operation
    string    操作，create和retry二选一
  items.[N].spec.waitTimeOut
    integer    Job等待时间，单位：秒
  items.[N].spec.type
    string    Job类别
  items.[N].spec.relatedObjects.{*}
    string    相关目标
  items.[N].spec.extendParam.{*}
    object    额外参数
  items.[N].status.status
    string    Job状态：
    - Running：运行中
    - TimedOut：运行超时
    - Succeeded：运行成功
    - Failed：运行失败
  items.[N].status.reason
    string    原因
  items.[N].status.startTime
    string    开始时间
  items.[N].status.finishTime
    string    结束时间
  kind
    string    API类型
  apiVersion
    string    API版本
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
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
    },
    {
      "apiVersion": "job.workflow.io/v1alpha1",
      "kind": "job",
      "metadata": {
        "creationTimestamp": "2025-11-10 07:23:12.442745 +0000 UTC",
        "name": "CreateConstraint_a6b24118",
        "uid": "5b0367b3-6651-4cef-8a4b-f93f377db5a4",
        "updateTimestamp": "2025-11-10 07:23:13.415506 +0000 UTC"
      },
      "spec": {
        "domainID": "05495693d180d3c90f9ec0171879f760",
        "extendParam": {
          "constraintID": "5044f128-0162-489a-b00f-3880c3f47832"
        },
        "operation": "create",
        "relatedObjects": {
          "fleet": "1bb7effb-2afc-4eb1-9818-8de8a2bd9c80"
        },
        "taskList": [
          {
            "apiVersion": "task.workflow.io/v1alpha1",
            "kind": "task",
            "metadata": {
              "creationTimestamp": "2025-11-10 07:23:12.451539 +0000 UTC",
              "name": "be72df63-7dfa-426d-acc9-6c426c4e979c",
              "uid": "866f323a-dbfa-4925-9324-f68c936c9992",
              "updateTimestamp": "2025-11-10 07:23:13.406122 +0000 UTC"
            },
            "spec": {
              "jobID": "5b0367b3-6651-4cef-8a4b-f93f377db5a4",
              "runway": "parallel",
              "target": "be72df63-7dfa-426d-acc9-6c426c4e979c",
              "targetType": "cluster",
              "type": "CreateConstraint",
              "waitTimeOut": 3600
            },
            "status": {
              "finishTime": "2025-11-10T15:23:12.808264+08:00",
              "startTime": "2025-11-10T15:23:12.60286+08:00",
              "status": "Succeeded"
            }
          }
        ],
        "type": "CreateConstraint",
        "waitTimeOut": 3600
      },
      "status": {
        "finishTime": "2025-11-10T15:23:13.414079+08:00",
        "startTime": "2025-11-10T15:23:12.455389+08:00",
        "status": "Succeeded"
      }
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
