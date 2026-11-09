# ListUserKeys

获取当前用户的密钥列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/user/keys`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
  --query
    optional    string    query    **参数解释：**
    key的标题名称。
    **取值范围：**
    字符串长度不少于1，不超过2000。
```

## 请求示例

```bash
hcloud CodeArtsRepo ListUserKeys/v4 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  keys.[N].id
    integer    **参数解释：**
    密钥id。
  keys.[N].title
    string    **参数解释：**
    密钥名称。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  keys.[N].key
    string    **参数解释：**
    公钥。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  keys.[N].created_at
    string    **参数解释：**
    创建时间。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  total
    integer    **参数解释：**
    结果条数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "keys": [
    {
      "created_at": "2022-12-14T11:22:57+08:00",
      "id": 2111842119,
      "key": "ssh-rsa AAAAB3...",
      "title": "lssh"
    }
  ],
  "total": 1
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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
