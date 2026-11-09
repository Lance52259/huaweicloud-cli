# UpdateStoredQuery

Update Resource Query Language

- 云服务：RC（RC）
- 接口版本：v1
- 请求方式：`PUT /v1/resource-center/stored-queries/{{query_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --query_id
    required    string    path    查询ID
  --expression
    required    string    body    ResourceQL 表达式
  --name
    required    string    body    ResourceQL 名字
  --description
    optional    string    body    ResourceQL 描述
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RC UpdateStoredQuery --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RC UpdateStoredQuery --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "string",
    "expression": "string",
    "name": "string"
  },
  "path": {
    "query_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RC UpdateStoredQuery --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    ResourceQL ID
  name
    string    ResourceQL 名字
  description
    string    ResourceQL 描述
  expression
    string    ResourceQL 表达式
  created
    string    ResourceQL 创建时间
  updated
    string    ResourceQL 更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created": "string",
  "description": "string",
  "expression": "string",
  "id": "string",
  "name": "string",
  "updated": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
