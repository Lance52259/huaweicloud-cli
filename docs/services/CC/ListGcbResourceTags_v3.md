# ListGcbResourceTags

查询账户全域互联带宽资源的标签

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`GET /v3/gcb/{{resource_id}}/tags`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --resource_id
    required    string    path    资源唯一标识符。
```

## 请求示例

```bash
hcloud CC ListGcbResourceTags/v3 --cli-profile=profileName --resource_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tags.[N].key
    string    标签键，最大长度128个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，中文。
  tags.[N].value
    string    标签值，最大长度255个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，点“.”，中文。
  request_id
    string    请求ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "d6bf8eeb1f2b6e503e88f3dc3024c7e7",
  "tags": [
    {
      "key": "DEV",
      "value": "DEV1"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
