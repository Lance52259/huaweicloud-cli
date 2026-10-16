# ListBackgroundTasks

查询实例的后台任务列表。

- 云服务：RocketMQ（RocketMQ）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**：
    实例ID。获取方法如下：调用“查询所有实例列表”接口，从响应体中获取实例ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --begin_time
    optional    string    query    **参数解释**：
    查询任务的最小时间，格式为YYYYMMDDHHmmss。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于等于0。
    **默认取值**：
    不涉及。
  --end_time
    optional    string    query    **参数解释**：
    查询任务的最大时间，格式为YYYYMMDDHHmmss。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --limit
    optional    integer    query    **参数解释**：
    查询数量。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --start
    optional    integer    query    **参数解释**：
    开启查询的任务编号。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于等于0。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud RocketMQ ListBackgroundTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RocketMQ ListBackgroundTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "begin_time": "value",
    "end_time": "value",
    "limit": 1,
    "start": 1
  }
}
```

```bash
hcloud RocketMQ ListBackgroundTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_count
    string    **参数解释**：
    任务数量。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  tasks.[N].id
    string    **参数解释**：
    任务ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  tasks.[N].name
    string    **参数解释**：
    任务名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  tasks.[N].user_name
    string    **参数解释**：
    用户名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  tasks.[N].user_id
    string    **参数解释**：
    用户ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  tasks.[N].params
    string    **参数解释**：
    任务参数。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  tasks.[N].status
    string    **参数解释**：
    任务状态。
    **约束限制**：
    不涉及。
    **取值范围**：
    - CREATED：后台任务状态为创建成功。
    - SUCCESS：后台任务状态为成功。
    - FAILED：后台任务状态为失败。
    - DELETED：后台任务状态为已删除。
    - EXECUTING：后台任务状态为执行中。
    - CANCELLED：定时任务状态为取消。
    **默认取值**：
    不涉及。
  tasks.[N].created_at
    string    **参数解释**：
    启动时间。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  tasks.[N].updated_at
    string    **参数解释**：
    结束时间。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_count": "1",
  "tasks": [
    {
      "created_at": "2020-06-23T03:00:03.471Z",
      "id": "ff80808272dcc90f0172df1e490f41b0",
      "name": "bindInstancePublicIp",
      "params": "{\"public_ip_id\":\"06a13350-4305-4338-9f0e-6b322bb1413d\",\"public_ip_address\":\"xx.xx.xx.xx\",\"enable_public_ip\":true}",
      "status": "SUCCESS",
      "updated_at": "2020-06-23T03:00:08.130Z",
      "user_id": "xxxxxxxx93ff484a828144c6xxxxxxxx",
      "user_name": "dms_test"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
