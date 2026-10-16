# UpdateApplicationInstanceResponseSchemaConfiguration

更新应用程序Schema属性映射配置，支持SAML断言中Subject属性映射以及Subject NameID格式。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenter（IdentityCenter）
- 接口版本：v1
- 请求方式：`PUT /v1/instances/{{instance_id}}/application-instances/{{application_instance_id}}/response-schema-configuration`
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
  --response_schema_config.subject.include
    required    string    body    是否包含NameID
  --response_schema_config.subject.name_id_format
    required    string    body    NameID的格式
  --response_schema_config.properties.{*}.attr_name_format
    optional    string    body    额外添加的属性的格式
  --response_schema_config.properties.{*}.include
    optional    string    body    是否包含额外属性
  --response_schema_config.supported_name_id_formats.[N]
    optional    array<string>    body    应用程序支持的Subject NameID格式
```

## 请求示例

1. 执行 `hcloud IdentityCenter UpdateApplicationInstanceResponseSchemaConfiguration --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IdentityCenter UpdateApplicationInstanceResponseSchemaConfiguration --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "response_schema_config": {
      "properties": {
        "{*}": {
          "attr_name_format": "value",
          "include": "value"
        }
      },
      "subject": {
        "include": "value",
        "name_id_format": "value"
      },
      "supported_name_id_formats": [
        {}
      ]
    }
  },
  "path": {
    "application_instance_id": "value",
    "instance_id": "value"
  }
}
```

```bash
hcloud IdentityCenter UpdateApplicationInstanceResponseSchemaConfiguration --cli-profile=profileName --cli-jsonInput=request.json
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
