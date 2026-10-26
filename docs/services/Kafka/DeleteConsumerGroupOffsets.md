# DeleteConsumerGroupOffsets

删除消费组在指定Topic的消费位点。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`POST /v2/kafka/{{project_id}}/instances/{{instance_id}}/groups/{{group}}/delete-offset`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --group
    required    string    path    消费组ID。
  --instance_id
    required    string    path    实例ID。
  --topics.[N]
    optional    array<string>    body    Topic列表
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Kafka DeleteConsumerGroupOffsets --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Kafka DeleteConsumerGroupOffsets --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "topics": [
      {}
    ]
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
hcloud Kafka DeleteConsumerGroupOffsets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  topics.[N].name
    string    Topic名称
  topics.[N].success
    boolean    消费位点删除是否成功
  topics.[N].error_code
    string    错误码
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "topics": [
    {
      "error_code": "",
      "name": "topic-1",
      "success": true
    },
    {
      "error_code": "",
      "name": "topic-2",
      "success": true
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
