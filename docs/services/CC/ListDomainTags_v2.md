# ListDomainTags

查询账户资源标签。此API为历史API，请优先使用《查询云连接实例的标签信息》、《查询带宽包的标签信息》。

- 云服务：CC（CC）
- 接口版本：v2
- 请求方式：`GET /v3/{{domain_id}}/ccaas/{{resource_type}}/tags`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    帐号ID
  --resource_type
    required    string    path    资源类型:
    - cloud-connection: 云连接
    - bandwidth-package: 带宽包
```

## 请求示例

```bash
hcloud CC ListDomainTags/v2 --cli-profile=profileName --domain_id=value --resource_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tags.[N].key
    string    键
  tags.[N].values.[N]
    array<string>    相同键的值列表
  request_id
    string    请求ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tags": [
    {
      "key": "key1",
      "values": [
        "value1",
        "value2"
      ]
    },
    {
      "key": "key2",
      "values": [
        "value1",
        "value2"
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
