# ListGcbTenantTags

查询账户全域互联带宽所有资源标签

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`GET /v3/gcb/tags`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
```

## 请求示例

```bash
hcloud CC ListGcbTenantTags/v3 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tags.[N].key
    string    键。
  tags.[N].values.[N]
    array<string>    值列表。
  total_count
    integer    总记录数。
  request_id
    string    请求ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "e3371202-7e85-4c16-bb4b-4e3c092734f7",
  "tags": [
    {
      "key": "key1",
      "values": [
        "value1",
        "value2"
      ]
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
