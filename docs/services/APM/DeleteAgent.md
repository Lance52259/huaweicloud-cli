# DeleteAgent

删除agent

- 云服务：APM（APM）
- 接口版本：v1
- 请求方式：`POST /v1/apm2/openapi/apm-service/agent-mgr/delete-agent`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --x-business-id
    required    integer    header    应用id。
  --business_id
    required    integer    body    应用id。
  --instance_list.[N]
    required    array<integer>    body    实例列表。
  --region
    required    string    body    region英文名称。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud APM DeleteAgent --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APM DeleteAgent --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "business_id": 0,
    "instance_list": [
      {}
    ],
    "region": "string"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud APM DeleteAgent --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  delete_status
    integer    删除状态。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "delete_status": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
