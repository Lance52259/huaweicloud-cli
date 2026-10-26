# BatchBindProviders

批量添加供应商关联到指定模型分组。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v3/ai-agents/model-groups/{{group_id}}/providers/batch`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --group_id
    required    string    path    模型组id。
  --provider_ids.[N]
    required    array<string>    body    供应商id列表。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace BatchBindProviders --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace BatchBindProviders --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "provider_ids": [
      {}
    ]
  },
  "path": {
    "group_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace BatchBindProviders --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    请求总数。
  success_count
    integer    成功绑定数量。
  failed_count
    integer    失败数量。
  failed_details.[N].provider_id
    string    供应商id。
  failed_details.[N].error_code
    string    错误码。
  failed_details.[N].error_msg
    string    错误信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "failed_count": 1,
  "failed_details": [
    {
      "error_code": "WKS.00312004",
      "error_msg": "Provider group association already exists",
      "provider_id": "provider-uuid-003"
    }
  ],
  "success_count": 2,
  "total": 3
}
```
### 成功响应示例（HTTP 207）

```json
{
  "failed_count": 1,
  "failed_details": [
    {
      "error_code": "WKS.00312004",
      "error_msg": "Provider group association already exists",
      "provider_id": "provider-uuid-002"
    }
  ],
  "success_count": 2,
  "total": 3
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
