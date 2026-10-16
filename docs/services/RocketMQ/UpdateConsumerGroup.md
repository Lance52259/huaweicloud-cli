# UpdateConsumerGroup

修改指定消费组参数。

- 云服务：RocketMQ（RocketMQ）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/instances/{{instance_id}}/groups/{{group}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --group
    required    string    path    **参数解释**：
    消费组名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --instance_id
    required    string    path    **参数解释**：
    实例ID。获取方法如下：调用“查询所有实例列表”接口，从响应体中获取实例ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --broadcast
    required    boolean    body    **参数解释**：
    是否设置为广播消费。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：使用广播消费。
    - false：不使用广播消费。
    **默认取值**：
    不涉及。
  --enabled
    required    boolean    body    **参数解释**：
    是否可以消费。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：可以消费。
    - false：不可以消费。
    **默认取值**：
    不涉及。
  --retry_max_time
    required    integer    body    **参数解释**：
    最大重试次数。
    **约束限制**：
    不涉及。
    **取值范围**：
    1~16。
    **默认取值**：
    不涉及。
  --brokers.[N]
    optional    array<string>    body    **参数解释**：
    关联的代理列表。
    **约束限制**：
    不涉及。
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
  --group_desc
    optional    string    body    **参数解释**：
    消费组描述。
    **约束限制**：
    不涉及。
    **取值范围**：
    0~200。
    **默认取值**：
    不涉及。
  --name
    optional    string    body    **参数解释**：
    待修改参数的消费组（消费组名称不支持修改）。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud RocketMQ UpdateConsumerGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RocketMQ UpdateConsumerGroup --skeleton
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
    "name": "value",
    "retry_max_time": 1
  },
  "path": {
    "group": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RocketMQ UpdateConsumerGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
