# ResetMessageOffsetWithEngine

Kafka实例不支持在线重置消费进度。在执行重置消费进度之前，必须停止被重置消费组客户端。

停止待重置消费组客户端，然后等待一段时间（即ConsumerConfig.SESSION_TIMEOUT_MS_CONFIG配置的时间，默认为1000毫秒）后，服务端才认为此消费组客户端已下线。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`PUT /v2/kafka/{{project_id}}/instances/{{instance_id}}/groups/{{group}}/reset-message-offset`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --group
    required    string    path    消费组名称。
  --instance_id
    required    string    path    实例ID。
  --partition
    required    integer    body    分区编号，默认值为-1，若传入值为-1，则重置所有分区。
  --topic
    required    string    body    Topic名称。
  --message_offset
    optional    integer    body    重置消费进度到指定偏移量。
    - 如果传入offset小于当前最小的offset，则重置到最小的offset。
    - 如果大于最大的offset，则重置到最大的offset。
    
    **message_offset、timestamp二者必选其一。**
  --timestamp
    optional    integer    body    重置消费进度到指定时间，格式为unix时间戳，单位为毫秒。
    - 如果传入timestamp早于当前最早的timestamp，则重置到最早的timestamp。
    - 如果晚于最晚的timestamp，则重置到最晚的timestamp。
    
    **message_offset、timestamp二者必选其一。**
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Kafka ResetMessageOffsetWithEngine --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Kafka ResetMessageOffsetWithEngine --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "message_offset": 0,
    "partition": 0,
    "timestamp": 0,
    "topic": "string"
  },
  "path": {
    "group": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Kafka ResetMessageOffsetWithEngine --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
