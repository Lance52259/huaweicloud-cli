# UpdateAccount

更新指定的账号信息。此操作只能由组织的管理账号调用。

- 云服务：Organizations（Organizations）
- 接口版本：v1
- 请求方式：`PATCH /v1/organizations/accounts/{{account_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --account_id
    required    string    path    账号的唯一标识符（ID）。
  --description
    optional    string    body    描述信息。如果为空字符串，则表示把描述信息设置为空。如果为NULL，则不做任何处理。
```

## 请求示例

```bash
hcloud Organizations UpdateAccount --cli-profile=profileName --account_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "account": {
    "description": "string",
    "id": "05261f923e80d3890f33c0056e9b3f80",
    "join_method": "invited",
    "joined_at": "2022-08-24T06:41:15Z",
    "name": "paas_iam_573331",
    "status": "active",
    "urn": "organizations::0a6d25d23900d45c0faac010e0fb4de0:account:o-fhkmi6mek7wlqdp6nideqhb47qwtjdsv/05261f923e80d3890f33c0056e9b3f80"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
