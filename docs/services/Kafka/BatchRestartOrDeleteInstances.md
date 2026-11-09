# BatchRestartOrDeleteInstances

批量重启或删除实例。

在实例重启过程中，客户端的生产与消费消息等请求会被拒绝。

实例删除后，实例中原有的数据将被删除，且没有备份，请谨慎操作。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/instances/action`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --action
    required    string    body    对实例的操作：restart、delete
  --all_failure
    optional    string    body    参数值为kafka，表示删除租户所有创建失败的Kafka实例。
  --force_delete
    optional    boolean    body    是否强删除，强删除实例不进入收回站。
  --instances.[N]
    optional    array<string>    body    实例的ID列表。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Kafka BatchRestartOrDeleteInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Kafka BatchRestartOrDeleteInstances --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": "restart",
    "all_failure": "kafka",
    "force_delete": true,
    "instances": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Kafka BatchRestartOrDeleteInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results.[N].result
    string    操作结果。
      - success: 操作成功
      - failed: 操作失败
  results.[N].instance
    string    实例ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "results": [
    {
      "instance": "019cacb7-4ff0-4d3c-9f33-f5f7b7fdc0e6",
      "result": "success"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
