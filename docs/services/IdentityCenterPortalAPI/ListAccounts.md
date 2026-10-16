# ListAccounts

列出分配给用户的所有账号

- 云服务：IdentityCenterPortalAPI（IdentityCenterPortalAPI）
- 接口版本：v1
- 请求方式：`GET /v1/assigned-accounts`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --access-token
    required    string    header    创建令牌接口调用签发的访问令牌
  --limit
    optional    integer    query    页面中最大结果数量。
  --marker
    optional    string    query    分页标记。非分页的接口，不使用该值。
```

## 请求示例

```bash
hcloud IdentityCenterPortalAPI ListAccounts --cli-profile=profileName --access-token=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "account_list": [
    {
      "account_id": "5146d03d8aaaaaaaaaaaabbae60620a5",
      "account_name": "example-account-name",
      "email_address": "email@example.com"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": null
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
