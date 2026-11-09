# CreateScheduleTask

批量实例内核版本定时升级

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/db-upgrade/schedule-task`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDBforopenGauss CreateScheduleTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss CreateScheduleTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "instance_ids": [
      {}
    ],
    "start_time": 1731738579000,
    "target_version": "8.103",
    "upgrade_action": "upgradeAutoCommit",
    "upgrade_type": "hotfix"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDBforopenGauss CreateScheduleTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
