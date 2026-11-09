# ListUserGpgKeys

获取当前用户的gpg_key列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/user/gpg-keys`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    integer    **参数解释：**
    记录id。
  created_at
    string    **参数解释：**
    创建时间。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  emails_with_verified_status.{*}
    boolean    **参数解释：**
    解析到的邮箱列表以及是否生效。
  fingerprint
    string    **参数解释：**
    主密/公钥的指纹格式。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  key
    string    **参数解释：**
    gpg的公钥。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  description
    string    **参数解释：**
    描述。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  title
    string    **参数解释：**
    gpg_key的标题。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  primary_keyid
    string    **参数解释：**
    主密/公钥primary_key的id。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  active
    boolean    **参数解释：**
    是否生效。
  subkeys.[N].id
    integer    **参数解释：**
    子公钥subkey的id。
  subkeys.[N].fingerprint
    string    **参数解释：**
    子公钥的指纹格式。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  subkeys.[N].gpg_key_id
    integer    **参数解释：**
    gpg_key的id。
  subkeys.[N].keyid
    string    **参数解释：**
    子密钥的id。
    **取值范围：**
    字符串长度不少于1，不超过1000。
```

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
