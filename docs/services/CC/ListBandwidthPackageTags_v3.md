# ListBandwidthPackageTags

查询带宽包的标签信息。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/ccaas/bandwidth-packages/tags`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    账号ID。
```

## 请求示例

```bash
hcloud CC ListBandwidthPackageTags/v3 --cli-profile=profileName --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "762f22e24aec86c3d61d8db870e87ead",
  "tags": [
    {
      "key": "key1",
      "values": [
        "value1"
      ]
    },
    {
      "key": "key2",
      "values": [
        "value2"
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
