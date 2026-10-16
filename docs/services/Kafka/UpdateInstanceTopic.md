# UpdateInstanceTopic

修改Kafka实例Topic

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/instances/{{instance_id}}/topics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --topics.[N].id
    optional    string    body    **参数解释**：
    Topic名称，不支持修改。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --topics.[N].new_partition_brokers.[N]
    optional    array<integer>    body    **参数解释**：
    增加分区时指定broker列表。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --topics.[N].new_partition_numbers
    optional    integer    body    **参数解释**：
    分区数。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --topics.[N].retention_time
    optional    integer    body    **参数解释**：
    老化时间，单位小时。
    **约束限制**：
    不涉及。
    **取值范围**：
    0-720。
    **默认取值**：
    不涉及。
  --topics.[N].sync_message_flush
    optional    boolean    body    **参数解释**：
    是否同步落盘。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：开启同步落盘。
    - false：不开启同步落盘。
    **默认取值**：
    不涉及。
  --topics.[N].sync_replication
    optional    boolean    body    **参数解释**：
    是否同步复制。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：开启同步复制。
    - false：不开启同步复制。
    **默认取值**：
    不涉及。
  --topics.[N].topic_desc
    optional    string    body    **参数解释**：
    Topic描述。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --topics.[N].topic_other_configs.[N].name
    optional    string    body    **参数解释**：
    配置名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --topics.[N].topic_other_configs.[N].value
    optional    string    body    **参数解释**：
    配置值。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud Kafka UpdateInstanceTopic --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Kafka UpdateInstanceTopic --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "topics": [
      {
        "id": "value",
        "new_partition_brokers": [
          {}
        ],
        "new_partition_numbers": 1,
        "retention_time": 1,
        "sync_message_flush": true,
        "sync_replication": true,
        "topic_desc": "value",
        "topic_other_configs": [
          {
            "name": "value",
            "value": "value"
          }
        ]
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Kafka UpdateInstanceTopic --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
