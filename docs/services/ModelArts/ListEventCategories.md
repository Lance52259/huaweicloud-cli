# ListEventCategories

获取事件类型列表接口用于获取训练管理中支持的事件类型列表。
该接口适用于以下场景：当用户需要了解训练管理中支持的事件类型，以便在创建或管理训练任务时进行相关配置时，可以通过此接口获取事件类型列表。使用该接口的前提条件是用户已登录且具有访问训练管理的权限。获取操作完成后，响应消息体中将包含所有支持的事件类型及其描述。若用户无权限访问或系统中无事件类型信息，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/training-event-categories`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --flavor_type
    optional    string    query    **参数解释**：规格类型
    **约束限制**：不涉及。
    **取值范围**：可选值如下：
    - CPU
    - GPU
    - Ascend
    
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud ModelArts ListEventCategories --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  event-categories.[N].id
    string    **参数解释**：事件类型id。
    **取值范围**：枚举值如下：
    - JobStarted：作业开始
    - JobCompleted：作业结束
    - JobFailed：作业失败
    - JobTerminated：作业终止
    - JobRestarted：作业重启
    - JobHanged：作业疑似卡死
    - JobPreempted：作业抢占
  event-categories.[N].name
    string    **参数解释**：事件类型名称。
    **取值范围**：不涉及。
  event-categories.[N].description
    string    **参数解释**：事件类型描述。
    **取值范围**：不涉及。
  event-categories.[N].notification
    boolean    **参数解释**：是否通知。
    **取值范围**：
    - true：通知
    - false：不通知
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "event-categories": [
    {
      "description": "Job started.",
      "id": "JobStarted",
      "name": "JobStarted",
      "notification": true
    },
    {
      "description": "Job completed.",
      "id": "JobCompleted",
      "name": "JobCompleted",
      "notification": true
    },
    {
      "description": "Job failed.",
      "id": "JobFailed",
      "name": "JobFailed",
      "notification": true
    },
    {
      "description": "Job terminated.",
      "id": "JobTerminated",
      "name": "JobTerminated",
      "notification": false
    },
    {
      "description": "Job restarted.",
      "id": "JobRestarted",
      "name": "JobRestarted",
      "notification": false
    },
    {
      "description": "Job hanged.",
      "id": "JobHanged",
      "name": "JobHanged",
      "notification": true
    },
    {
      "description": "Job preempted.",
      "id": "JobPreempted",
      "name": "JobPreempted",
      "notification": false
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
