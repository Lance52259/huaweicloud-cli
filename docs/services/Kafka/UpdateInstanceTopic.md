# UpdateInstanceTopic

修改Kafka实例Topic

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/instances/{{instance_id}}/topics`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud Kafka UpdateInstanceTopic --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Kafka UpdateInstanceTopic --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "topics": [
      {
        "id": "string",
        "new_partition_brokers": [
          {}
        ],
        "new_partition_numbers": 0,
        "retention_time": 0,
        "sync_message_flush": true,
        "sync_replication": true,
        "topic_desc": "string",
        "topic_other_configs": [
          {
            "name": "string",
            "value": "string"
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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Kafka UpdateInstanceTopic --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
