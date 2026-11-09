# CreateDomain

创建防护域名

- 云服务：EdgeSec（EdgeSec）
- 接口版本：v2
- 请求方式：`POST /v1/edgesec/configuration/domains`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_name
    required    string    body    防护域名（可带端口）
  --enterprise_project_id
    required    string    body    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id，默认为0
  --description
    optional    string    body    域名描述
  --policy_id
    optional    string    body    防护域名关联的策略id
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud EdgeSec CreateDomain --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EdgeSec CreateDomain --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "test",
    "domain_name": "xxx.test.com",
    "enterprise_project_id": "0",
    "policy_id": "349ddaea671b4a44b9d4ca37c26f7e62"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud EdgeSec CreateDomain --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
