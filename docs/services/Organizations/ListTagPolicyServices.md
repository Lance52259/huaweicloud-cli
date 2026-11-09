# ListTagPolicyServices

列出被添加到标签策略强制执行的资源类型。

- 云服务：Organizations（Organizations）
- 接口版本：v1
- 请求方式：`GET /v1/organizations/tag-policy-services`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
```

## 请求示例

```bash
hcloud Organizations ListTagPolicyServices --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  services.[N].service_name
    string    服务名称。
  services.[N].resource_types.[N]
    array<string>    资源类型。
  services.[N].support_all
    boolean    resource_type是否支持全量选择，即*
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "services": [
    {
      "resource_types": [
        "account",
        "ou"
      ],
      "service_name": "string",
      "support_all": true
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
