# ListUserGpgKeys

获取当前用户的gpg_key列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/user/gpg-keys`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --query
    optional    string    query    **参数解释：**
    key的标题名称。
    **取值范围：**
    字符串长度不少于1，不超过2000。
```

## 请求示例

```bash
hcloud CodeArtsRepo ListUserGpgKeys/v4 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "active": true,
  "created_at": "2025-04-09T17:37:49+08:00",
  "description": "---",
  "emails_with_verified_status": {
    "1@email.com": false
  },
  "fingerprint": "---",
  "id": 116,
  "key": "-----",
  "primary_keyid": "---",
  "subkeys": [
    {
      "fingerprint": "---",
      "gpg_key_id": 116,
      "id": 159,
      "keyid": "---"
    }
  ],
  "title": "test_gpg"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CH.004403",
  "error_msg": "您没有操作权限，请升级权限后重试。"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "CH.004404",
  "error_msg": "Group Not Found. Group Not Found"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
