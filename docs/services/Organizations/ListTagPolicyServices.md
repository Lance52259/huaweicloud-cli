# ListTagPolicyServices

列出被添加到标签策略强制执行的资源类型。

- 云服务：Organizations（Organizations）
- 接口版本：v1
- 请求方式：`GET /v1/organizations/tag-policy-services`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
```

## 请求示例

```bash
hcloud Organizations ListTagPolicyServices --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
