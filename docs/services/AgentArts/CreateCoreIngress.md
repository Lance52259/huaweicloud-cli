# CreateCoreIngress

该接口用于创建一个新的Ingress配置。
**适用场景**：
创建Agent运行时入口网关配置。
**异步任务确认方式**：
调用创建接口后，通过查询Ingress详情接口查询status字段，当status变为ACTIVE时表示创建成功，变为FAILED时表示创建失败。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`POST /v1/core/ingresses`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --name
    required    string    body    **参数解释**：
    Ingress名称，同一账号下名称不可重复。
  --description
    optional    string    body    **参数解释**：
    Ingress描述信息。
  --enable_public_network
    optional    boolean    body    **参数解释**：
    是否启用公网访问。
  --vpc.subnet_id
    optional    string    body    **参数解释**：
    子网ID。
  --vpc.vpc_id
    optional    string    body    **参数解释**：
    VPC ID。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AgentArts CreateCoreIngress --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts CreateCoreIngress --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "test create policy",
    "enable_public_network": false,
    "name": "test-ingress",
    "vpc": {
      "subnet_id": "subnet-d4e5f6",
      "vpc_id": "vpc-a1b2c3"
    }
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AgentArts CreateCoreIngress --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  id
    string    **参数解释**:
    Ingress ID。
  name
    string    **参数解释**:
    Ingress名称。
  description
    string    **参数解释**:
    Ingress描述。
  status
    string    **参数解释**:
    Ingress状态。
  enable_public_network
    boolean    **参数解释**:
    是否启用公网访问。
  public_domain_name
    string    **参数解释**:
    公网域名。
  created_at
    string    **参数解释**:
    资源创建时间。
  updated_at
    string    **参数解释**:
    资源最后更新时间。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "created_at": "2023-01-01T01:01:01Z",
  "description": "test create policy",
  "enable_public_network": true,
  "id": "a3bad420-33b8-4e26-e99b-bdf67aa8e72b",
  "name": "test-ingress",
  "public_domain_name": "www.public.com",
  "status": "ACTIVE",
  "updated_at": "2023-01-01T01:01:01Z"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AgentArts.03000400",
  "error_msg": "请求参数错误：name字段不能为空"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AgentArts.03000401",
  "error_msg": "认证令牌已过期，请重新登录"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "coded_authorization_message": "eyJlcnJvciI6ICJVbmF1dGhvcml6ZWQifQ==",
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "AgentArts.03000403",
  "error_msg": "无权访问该资源"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "AgentArts.03000404",
  "error_msg": "资源不存在：runtime_id为xxx的资源未找到"
}
```
### 错误响应示例（HTTP 409）

```json
{
  "error_code": "AgentArts.03000409",
  "error_msg": "资源冲突：已存在同名资源"
}
```
### 错误响应示例（HTTP 429）

```json
{
  "error_code": "AgentArts.03000429",
  "error_msg": "请求过于频繁，请稍后重试"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AgentArts.03000500",
  "error_msg": "服务器内部错误，请稍后重试"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
