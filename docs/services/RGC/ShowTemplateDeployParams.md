# ShowTemplateDeployParams

查询模板的部署参数。

- 云服务：RGC（RGC）
- 接口版本：v1
- 请求方式：`GET /v1/rgc/templates/{{template_name}}/deploy-params`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --template_name
    required    string    path    模板名称。
  --version
    required    string    query    模板版本。
  --account_id
    optional    string    query    纳管账号ID。
```

## 请求示例

```bash
hcloud RGC ShowTemplateDeployParams --cli-profile=profileName --template_name=value --version=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  variables.[N].default
    object    变量默认值。
  variables.[N].name
    string    变量名称。
  variables.[N].description
    string    变量描述。
  variables.[N].nullable
    boolean    变量是否可以为空。
  variables.[N].sensitive
    boolean    变量是否为敏感字段。
  variables.[N].type
    string    变量类型。
  variables.[N].validations.[N].condition
    string    校验表达式。
  variables.[N].validations.[N].error_message
    string    校验失败后的错误信息。
  variables.[N].latest_param
    string    最近一次的部署参数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "variables": [
    {
      "default": "object",
      "description": "string",
      "name": "string",
      "nullable": "boolean",
      "sensitive": "boolean",
      "type": "string",
      "validations": [
        {
          "condition": "string",
          "error_message": "string"
        }
      ]
    }
  ]
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
