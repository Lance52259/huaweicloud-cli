# UpdateApplicationInstanceActiveCertificate

激活应用程序实例证书，实现证书轮转。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenter（IdentityCenter）
- 接口版本：v1
- 请求方式：`PUT /v1/instances/{{instance_id}}/application-instances/{{application_instance_id}}/certificates/{{certificate_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --application_instance_id
    required    string    path    应用程序实例ID，以app-ins-为前缀
  --certificate_id
    required    string    path    应用程序证书全局唯一标识符（ID）
  --instance_id
    required    string    path    IAM Identity Center实例的全局唯一标识符（ID）
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IdentityCenter UpdateApplicationInstanceActiveCertificate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IdentityCenter UpdateApplicationInstanceActiveCertificate --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "application_instance_id": "value",
    "certificate_id": "value",
    "instance_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IdentityCenter UpdateApplicationInstanceActiveCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  application_instance_certificate
    string    应用程序证书
  application_instance_certificate.algorithm
    string    证书生成算法
  application_instance_certificate.certificate
    string    应用程序证书
  application_instance_certificate.certificate_id
    string    应用程序证书Id
  application_instance_certificate.expiry_date
    integer    证书过期时间
  application_instance_certificate.status
    string    证书状态
  application_instance_certificate.key_size
    string    密钥大小
  application_instance_certificate.issue_date
    integer    证书生成时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "application_instance_certificate": {
    "algorithm": "SHA256withRSA",
    "certificate": "certificate text",
    "certificate_id": "cer-5c81c5ce-c16c-4a5d-8e55-f491f2239f1a",
    "expiry_date": 1767916800000,
    "issue_date": 1752048619976,
    "key_size": "3072",
    "status": "ACTIVE"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
