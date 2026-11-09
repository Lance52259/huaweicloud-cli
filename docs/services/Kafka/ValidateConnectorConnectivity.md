# ValidateConnectorConnectivity

校验Connector连通性。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/instances/{{instance_id}}/connector/validate`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
  --type
    required    string    body    **参数解释**：
    Smart Connect任务类型。
    **取值范围**：
    - OBS_SINK：转储。
    - KAFKA_REPLICATOR_SOURCE：Kafka数据复制。
  --task.bootstrap_servers
    optional    string    body    **参数解释**：
    对端Kafka实例地址。（仅源端类型为Kafka时会显示）
    **取值范围**：
    不涉及。
  --task.cluster_name
    optional    string    body    **参数解释**：
    对端Kafka实例别名。（仅源端类型为Kafka时会显示）
    **取值范围**：
    不涉及。
  --task.compression_type
    optional    string    body    **参数解释**：
    压缩算法。（仅源端类型为Kafka时会显示）
    **取值范围**：
    - none
    - gzip
    - snappy
    - lz4
    - zstd
  --task.consumer_strategy
    optional    string    body    **参数解释**：
    启动偏移量。（仅源端类型为Kafka时会显示）
    **取值范围**：
    - latest：获取最新的数据。
    - earliest：获取最早的数据。
  --task.current_cluster_name
    optional    string    body    **参数解释**：
    当前Kafka实例别名。（仅源端类型为Kafka时会显示）
    **取值范围**：
    不涉及。
  --task.direction
    optional    string    body    **参数解释**：
    同步方向。（仅源端类型为Kafka时会显示）
    **取值范围**：
    - pull：拉取。
    - push：推送。
    - two-way：双向。
  --task.instance_id
    optional    string    body    **参数解释**：
    对端Kafka实例ID。（仅源端类型为Kafka时会显示）
    **取值范围**：
    不涉及。
  --task.provenance_header_enabled
    optional    boolean    body    **参数解释**：
    是否添加来源header。（仅源端类型为Kafka时会显示）
    **取值范围**：
    - true：添加来源header。
    - false：不添加来源header。
  --task.rename_topic_enabled
    optional    boolean    body    **参数解释**：
    是否重命名Topic。（仅源端类型为Kafka时会显示）
    **取值范围**：
    - true：重命名Topic。
    - false：不进行重命名Topic。
  --task.replication_factor
    optional    integer    body    **参数解释**：
    副本数。（仅源端类型为Kafka时会显示）
    **取值范围**：
    不涉及。
  --task.sasl_mechanism
    optional    string    body    **参数解释**：
    对端Kafka认证机制。（仅源端类型为Kafka时会显示）
    **取值范围**：
    - PLAIN
    - SCRAM-SHA-512
  --task.security_protocol
    optional    string    body    **参数解释**：
    对端Kafka认证方式。（仅源端类型为Kafka时会显示）
    **取值范围**：
    - PLAINTEXT：不开启SSL，明文传输。
    - SASL_SSL：采用SASL方式进行认证，数据通过SSL证书进行加密传输，安全性更高。
    - SASL_PLAINTEXT：采用SASL方式进行认证，数据通过明文传输，性能更好。
  --task.sync_consumer_offsets_enabled
    optional    boolean    body    **参数解释**：
    是否同步消费进度。（仅源端类型为Kafka时会显示）
    **取值范围**：
    - true：同步消费进度
    - false：不同步消费进度
  --task.task_num
    optional    integer    body    **参数解释**：
    任务数。（仅源端类型为Kafka时会显示）
    **取值范围**：
    不涉及。
  --task.topics_mapping
    optional    string    body    **参数解释**：
    Topic映射。（仅源端类型为Kafka时会显示）
    **取值范围**：
    不涉及。
  --task.user_name
    optional    string    body    **参数解释**：
    对端Kafka用户名。（仅源端类型为Kafka时会显示）
    **取值范围**：
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Kafka ValidateConnectorConnectivity --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Kafka ValidateConnectorConnectivity --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "task": {
      "bootstrap_servers": "string",
      "cluster_name": "string",
      "compression_type": "string",
      "consumer_strategy": "string",
      "current_cluster_name": "string",
      "direction": "string",
      "instance_id": "string",
      "provenance_header_enabled": true,
      "rename_topic_enabled": true,
      "replication_factor": 0,
      "sasl_mechanism": "string",
      "security_protocol": "string",
      "sync_consumer_offsets_enabled": true,
      "task_num": 0,
      "topics_mapping": "string",
      "user_name": "string"
    },
    "type": "string"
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
hcloud Kafka ValidateConnectorConnectivity --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
