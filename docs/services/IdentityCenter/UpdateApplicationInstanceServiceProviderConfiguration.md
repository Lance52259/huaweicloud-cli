# UpdateApplicationInstanceServiceProviderConfiguration

更新应用程序实例服务提供商配置。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenter（IdentityCenter）
- 接口版本：v1
- 请求方式：`PUT /v1/instances/{{instance_id}}/application-instances/{{application_instance_id}}/service-provider-configuration`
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
  --service_provider_config.audience
    required    string    body    SAML受众
  --service_provider_config.consumers.[N].binding
    required    string    body    SAML传输协议
  --service_provider_config.consumers.[N].default_value
    required    boolean    body    是否是默认接收方
  --service_provider_config.consumers.[N].location
    required    string    body    SAML ACS Url
  --service_provider_config.require_request_signature
    optional    boolean    body    是否需要签名
  --service_provider_config.start_url
    optional    string    body    应用程序启动Url
```

## 请求示例

1. 执行 `hcloud IdentityCenter UpdateApplicationInstanceServiceProviderConfiguration --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IdentityCenter UpdateApplicationInstanceServiceProviderConfiguration --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "service_provider_config": {
      "audience": "value",
      "consumers": [
        {
          "binding": "value",
          "default_value": true,
          "location": "value"
        }
      ],
      "require_request_signature": true,
      "start_url": "value"
    }
  },
  "path": {
    "application_instance_id": "value",
    "instance_id": "value"
  }
}
```

```bash
hcloud IdentityCenter UpdateApplicationInstanceServiceProviderConfiguration --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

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
