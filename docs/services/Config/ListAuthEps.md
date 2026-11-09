# ListAuthEps

Returns a list of enterprise project

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`GET /v1/resource-manager/domains/{{domain_id}}/enterprise-projects-by-action`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    帐号ID
  --auth_action
    required    string    query    action of the auth
  --limit
    optional    integer    query    最大的返回数量
  --offset
    optional    integer    query    分页偏移
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Config ListAuthEps --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config ListAuthEps --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "auth_action": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Config ListAuthEps --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  enterprise_projects.[N]
    array<string>    企业项目id
  total_count
    integer    企业项目id总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "enterprise_projects": [
    "string"
  ],
  "total_count": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
