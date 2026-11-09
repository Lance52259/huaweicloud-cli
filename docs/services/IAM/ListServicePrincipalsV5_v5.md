# ListServicePrincipalsV5

该接口可以用于获取全部服务主体。

- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`GET /v5/service-principals`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Language
    optional    string    header    选择接口返回的信息的语言，可以为中文（"zh-cn"）或英文（"en-us"），默认为中文。
  --limit
    optional    integer    query    每页显示的条目数量，范围为1到200条，默认为100条。
  --marker
    optional    string    query    分页标记，长度为4到400个字符，只包含字母、数字、"+"、"/"、"="、"-"和"_"的字符串。
```

## 请求示例

```bash
hcloud IAM ListServicePrincipalsV5/v5 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  service_principals.[N].service_principal
    string    服务主体，由"service."开头，后跟一个长度为1到56个字符，只包含字母、数字和"-"的字符串。
  service_principals.[N].service_catalog
    string    云服务名称。
  service_principals.[N].display_name
    string    用于显示的服务主体名称。
  service_principals.[N].description
    string    服务主体的描述。
  page_info.next_marker
    string    如果存在，则表示还有后续的条目未显示在当前返回体中。请使用该值作为下一次请求的分页标记参数以获得下一页信息。请反复调用该接口直至该字段不存在。
  page_info.current_count
    integer    本页返回条目数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 1,
    "next_marker": "marker"
  },
  "service_principals": [
    {
      "description": "description",
      "display_name": "display_name",
      "service_catalog": "XXX",
      "service_principal": "service.xxx"
    }
  ]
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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
