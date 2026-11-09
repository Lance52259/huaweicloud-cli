# BatchPushCertificate

批量推送SSL证书到弹性负载均衡（Elastic Load Balance，简称ELB）、Web应用防火墙（Web Application Firewall，WAF）、CDN（Content Delivery Network，内容分发网络）等其它华为云产品中。

- 云服务：SCM（SCM）
- 接口版本：v3
- 请求方式：`POST /v3/scm/certificates/{{certificate_id}}/batch-push`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --certificate_id
    required    string    path    证书id。
  --target_projects.[N]
    required    array<string>    body    推送到的目标服务所在的区域，CDN、ELB、WAF。
  --target_service
    required    string    body    证书推送的目标服务，当前仅支持：CDN、WAF、ELB。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SCM BatchPushCertificate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SCM BatchPushCertificate --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "target_projects": [
      {}
    ],
    "target_service": "string"
  },
  "path": {
    "certificate_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SCM BatchPushCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results.[N].project_name
    string    推送区域名称，如cn-north-7。
  results.[N].cert_id
    string    目标证书ID。
  results.[N].message
    string    推送结果。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "results": [
    {
      "cert_id": "scs16751254852691",
      "message": "success",
      "project_name": "cn-north-7"
    }
  ]
}
```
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
