# ShowBuiltInConformancePackTemplate

根据ID获取单个预定义合规规则包模板。

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`GET /v1/resource-manager/conformance-packs/templates/{{template_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    选择接口返回的信息的语言，默认为"zh-cn"中文
  --template_id
    required    string    path    合规规则包模板ID。
```

## 请求示例

```bash
hcloud Config ShowBuiltInConformancePackTemplate --cli-profile=profileName --template_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "description": "预定义合规包模板示例。",
  "id": "k0123456789",
  "parameters": {
    "listOfAllowedFlavors": {
      "allowed_values": [
        "STAT"
      ],
      "default_value": "STAT",
      "description": "The list of allowed flavor types.",
      "type": "Array"
    }
  },
  "template_body": "Omit it.",
  "template_key": "example-001.yaml"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
