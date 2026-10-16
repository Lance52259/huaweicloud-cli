# ListRocketMqMigrationTask

1. 查询实例下所有迁移任务
2. 查询指定迁移任务信息

- 云服务：RocketMQ（RocketMQ）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/metadata`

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
  --id
    optional    string    query    **参数解释**：
    任务ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --limit
    optional    integer    query    **参数解释**：
    当前页大小。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --name
    optional    string    query    **参数解释**：
    vhost名称
    **约束限制**：
    - 查询vhost列表时，该字段可为空。
    - 查询exchange列表时，该字段为exchange所属vhost名称。
    - 查询queue列表时，该字段为queue所属vhost-所属exchange，例vhost1-exchange1。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --offset
    optional    integer    query    **参数解释**：
    当前页，从1开始。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --type
    optional    string    query    **参数解释**：
    查询类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - vhost：虚拟主机。
    - exchange：交换机。
    - queue：队列。
    - all：所有。           
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud RocketMQ ListRocketMqMigrationTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RocketMQ ListRocketMqMigrationTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "type": "value"
  }
}
```

```bash
hcloud RocketMQ ListRocketMqMigrationTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    **参数解释**：
    元数据迁移任务总数。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  task.[N].id
    string    **参数解释**：
    元数据迁移任务ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  task.[N].name
    string    **参数解释**：
    元数据迁移任务名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  task.[N].start_date
    string    **参数解释**：
    元数据迁移任务开始时间。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  task.[N].status
    string    **参数解释**：
    元数据迁移任务状态。
    **约束限制**：
    不涉及。
    **取值范围**：
    - creating：创建中。
    - starting：迁移中。
    - failed：迁移失败。
    - finished：迁移完成。
    **默认取值**：
    不涉及。
  task.[N].type
    string    **参数解释**：
    元数据迁移类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - rocketmq：从rocketmq迁移到rocketmq。
    - rabbitToRocket：从rabbitmq迁移到rocketmq。
    **默认取值**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task": [
    {
      "id": "6cf4dcd3-8471-4139-8b5b-8a3a71f704c7",
      "name": "task-932331847",
      "start_date": "2023-03-13 19:43:32.12",
      "status": "finished",
      "type": "rabbitToRocket"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
