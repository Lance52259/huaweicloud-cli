# PushCertificate

推送SSL证书到弹性负载均衡（Elastic Load Balance，简称ELB）、Web应用防火墙（Web Application Firewall，WAF）、CDN（Content Delivery Network，内容分发网络）等其它华为云产品中。

- 云服务：SCM（SCM）
- 接口版本：v3
- 请求方式：`POST /v3/scm/certificates/{{certificate_id}}/push`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --certificate_id
    required    string    path    证书id。
  --target_project
    required    string    body    推送到的目标服务所在的区域。
  --target_service
    required    string    body    证书推送的目标服务，当前仅支持：CDN、WAF、ELB。
```

## 请求示例

```bash
hcloud SCM PushCertificate --cli-profile=profileName --certificate_id=value --target_project=value --target_service=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 401）

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
