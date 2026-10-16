# CreateScheduleTask

批量实例内核版本定时升级

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/db-upgrade/schedule-task`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
      - zh-cn
      - en-us
    
    **默认取值**:
    en-us
  --instance_ids.[N]
    required    array<string>    body    实例ID列表。
  --start_time
    required    string    body    任务开始时间。
  --target_version
    required    string    body    实例升级目标版本。
  --upgrade_action
    required    string    body    实例升级操作。
  --upgrade_type
    required    string    body    实例升级类型。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss CreateScheduleTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss CreateScheduleTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "instance_ids": [
      {}
    ],
    "start_time": "value",
    "target_version": "value",
    "upgrade_action": "value",
    "upgrade_type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss CreateScheduleTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_tasks.[N].task_id
    string    任务ID。
  instance_tasks.[N].task_name
    string    任务名称。
  instance_tasks.[N].instance_id
    string    **参数解释**:
    实例ID。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance_tasks": [
    {
      "instance_id": "8656749fbc834b18a18af154566a2729in14",
      "task_id": "87cd3efd-6b6c-42b4-8d53-7f81a527f62f",
      "task_name": "HOTFIX_VERSION_UPGRADE"
    },
    {
      "instance_id": "5f49a39298384aee960298d54b9cdcd9in14",
      "task_id": "38ab5472-cd4c-4580-84cb-90af6672be7a",
      "task_name": "HOTFIX_VERSION_UPGRADE"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
