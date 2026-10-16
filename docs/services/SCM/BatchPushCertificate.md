# BatchPushCertificate

批量推送SSL证书到弹性负载均衡（Elastic Load Balance，简称ELB）、Web应用防火墙（Web Application Firewall，WAF）、CDN（Content Delivery Network，内容分发网络）等其它华为云产品中。

- 云服务：SCM（SCM）
- 接口版本：v3
- 请求方式：`POST /v3/scm/certificates/{{certificate_id}}/batch-push`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --certificate_id
    required    string    path    证书id。
  --target_projects.[N]
    required    array<string>    body    推送到的目标服务所在的区域，CDN、ELB、WAF。
  --target_service
    required    string    body    证书推送的目标服务，当前仅支持：CDN、WAF、ELB。
```

## 请求示例

1. 执行 `hcloud SCM BatchPushCertificate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SCM BatchPushCertificate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "target_projects": [
      {}
    ],
    "target_service": "value"
  },
  "path": {
    "certificate_id": "value"
  }
}
```

```bash
hcloud SCM BatchPushCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
