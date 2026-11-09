# BatchRestartOrDeleteInstances

批量删除实例。

实例删除后，实例中原有的数据将被删除，且没有备份，请谨慎操作。

- 云服务：RabbitMQ（RabbitMQ）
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
    required    string    body    对实例的操作：delete
  --all_failure
    optional    string    body    是否批量删除创建失败的实例。
    
    当参数值为“rabbitmq”时，删除租户所有创建失败的实例，此时请求参数instances可为空。
  --force_delete
    optional    boolean    body    **参数解释**：
    是否强删除。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：强删除，强删除实例不进入回收站。
    - false：弱删除，实例进入回收站。
    **默认取值**：
    不涉及。
  --instances.[N]
    optional    array<string>    body    实例的ID列表。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RabbitMQ BatchRestartOrDeleteInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RabbitMQ BatchRestartOrDeleteInstances --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": "delete",
    "all_failure": "rabbitmq",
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
hcloud RabbitMQ BatchRestartOrDeleteInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results.[N].result
    string    操作结果：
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
