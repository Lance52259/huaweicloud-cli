# CreateConsumerGroupOrBatchDeleteConsumerGroup

创建消费组或批量删除消费组。

- 云服务：RocketMQ（RocketMQ）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/instances/{{instance_id}}/groups`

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
  --action
    optional    string    query    **参数解释**：
    批量删除消费组时使用，不配置则为创建接口。
    **约束限制**：
    不涉及。
    **取值范围**：
    - delete：删除。
    **默认取值**：
    不涉及。
  --broadcast
    optional    boolean    body    **参数解释**：
    是否设置为广播消费。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：使用广播消费。
    - false：不使用广播消费。
    **默认取值**：
    不涉及。
  --brokers.[N]
    optional    array<string>    body    **参数解释**：
    关联的代理列表。
    **约束限制**：
    仅RocketMQ实例4.8.0版本需要填写此参数。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --consume_orderly
    optional    boolean    body    **参数解释**：
    是否按顺序消费。
    **约束限制**：
    仅RocketMQ实例5.x版本需要填写此参数。[华为云Stack不支持此参数。](tag:hcs,hcs_oemout)
    **取值范围**：
    - true：顺序消费。
    - false：不按顺序消费。
    **默认取值**：
    不涉及。
  --enabled
    optional    boolean    body    **参数解释**：
    是否可以消费。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：可以消费。
    - false：不可以消费。
    **默认取值**：
    不涉及。
  --group_desc
    optional    string    body    **参数解释**：
    消费组描述。
    **约束限制**：
    不涉及。
    **取值范围**：
    0~200。
    **默认取值**：
    不涉及。
  --groups.[N]
    optional    array<string>    body    **参数解释**：
    需要删除的消费组名称列表。
    **约束限制**：
    当批量删除消费组时必填。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --name
    optional    string    body    **参数解释**：
    消费组名称。
    **约束限制**：
    只能由英文字母、数字、百分号、竖线、中划线、下划线组成，长度3~64个字符。
    当创建消费组时必填。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --retry_max_time
    optional    integer    body    **参数解释**：
    最大重试次数。
    **约束限制**：
    不涉及。
    **取值范围**：
    1~16。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud RocketMQ CreateConsumerGroupOrBatchDeleteConsumerGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RocketMQ CreateConsumerGroupOrBatchDeleteConsumerGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "broadcast": true,
    "brokers": [
      {}
    ],
    "consume_orderly": true,
    "enabled": true,
    "group_desc": "value",
    "groups": [
      {}
    ],
    "name": "value",
    "retry_max_time": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "action": "value"
  }
}
```

```bash
hcloud RocketMQ CreateConsumerGroupOrBatchDeleteConsumerGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    **参数解释**：
    删除消费组的任务ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  name
    string    **参数解释**：
    创建成功的消费组名称。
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
  "job_id": "8abfa7b27fd97930017fd99a8aab0165",
  "name": "consumer-group-test"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
