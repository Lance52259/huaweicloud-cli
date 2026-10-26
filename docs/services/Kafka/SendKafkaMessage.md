# SendKafkaMessage

在控制台发送指定消息到Kafka实例。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/instances/{{instance_id}}/messages/action`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --action_id
    required    string    query    动作ID，生产消息对应的action_id为send。
  --body
    required    string    body    消息内容
  --topic
    required    string    body    Kafka的Topic
  --property_list.[N].name
    optional    string    body    特性名字
  --property_list.[N].value
    optional    string    body    特性值
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Kafka SendKafkaMessage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Kafka SendKafkaMessage --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "body": "value",
    "property_list": [
      {
        "name": "value",
        "value": "value"
      }
    ],
    "topic": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "action_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Kafka SendKafkaMessage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  topic
    string    Kafka的Topic
  body
    string    消息内容
  property_list.[N]
    array<object>    Topic的分区信息等
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "body": "XXXX",
  "property_list": [],
  "topic": "XXXX"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
