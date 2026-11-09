# ListRegisteredServicesForAuthSchemaV5

该接口可以用于查询已注册云服务列表。

- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`GET /v5/authorization-schemas/registered-services`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --limit
    optional    integer    query    每页显示的条目数量，范围为1到200条，默认为100条。
  --marker
    optional    string    query    分页标记，长度为4到400个字符，只包含字母、数字、"+"、"/"、"="、"-"和"_"的字符串。
```

## 请求示例

```bash
hcloud IAM ListRegisteredServicesForAuthSchemaV5/v5 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  service_codes.[N]
    array<string>    服务名称缩写。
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
    "current_count": 2,
    "next_marker": "marker"
  },
  "service_codes": [
    "service1",
    "service2"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
