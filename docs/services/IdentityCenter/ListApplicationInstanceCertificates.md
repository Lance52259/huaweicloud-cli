# ListApplicationInstanceCertificates

查询应用程序实例证书列表。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenter（IdentityCenter）
- 接口版本：v1
- 请求方式：`GET /v1/instances/{{instance_id}}/application-instances/{{application_instance_id}}/certificates`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --application_instance_id
    required    string    path    应用程序实例ID，以app-ins-为前缀
  --instance_id
    required    string    path    IAM Identity Center实例的全局唯一标识符（ID）
  --limit
    optional    integer    query    每个请求返回的最大结果数。
  --marker
    optional    string    query    分页标记
```

## 请求示例

1. 执行 `hcloud IdentityCenter ListApplicationInstanceCertificates --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IdentityCenter ListApplicationInstanceCertificates --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "application_instance_id": "value",
    "instance_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value"
  }
}
```

```bash
hcloud IdentityCenter ListApplicationInstanceCertificates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "application_instance_certificates": [
    {
      "algorithm": "SHA256withRSA",
      "certificate": "certificate text",
      "certificate_id": "cer-5c81c5ce-c16c-4a5d-8e55-f491f2239f1a",
      "expiry_date": 1767916800000,
      "issue_date": 1752048619976,
      "key_size": "3072",
      "status": "ACTIVE"
    },
    {
      "algorithm": "SHA256withRSA",
      "certificate": "certificate text",
      "certificate_id": "cer-a96ccdb1-5556-4454-a6ed-1415774d6693",
      "expiry_date": 1769558400000,
      "issue_date": 1753706674547,
      "key_size": "3072",
      "status": "INACTIVE"
    }
  ],
  "page_info": {
    "current_count": 2,
    "next_marker": null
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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
