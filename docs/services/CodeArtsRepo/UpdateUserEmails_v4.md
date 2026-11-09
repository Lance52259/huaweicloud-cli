# UpdateUserEmails

更新邮箱

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`PUT /v4/user/emails`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --email
    optional    string    body    **参数解释：**
    邮箱。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  --verify_code
    optional    string    body    **参数解释：**
    验证码。
    **取值范围：**
    字符串长度不少于1，不超过1000。
```

## 请求示例

```bash
hcloud CodeArtsRepo UpdateUserEmails/v4 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    integer    **参数解释：**
    用户id。
  name
    string    **参数解释：**
    用户名称。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  username
    string    **参数解释：**
    用户长id。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  state
    string    **参数解释：**
    用户状态 active 活跃用户 blocked 锁定禁用用户。
  created_at
    string    **参数解释：**
    创建时间。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  updated_at
    string    **参数解释：**
    更新时间。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  last_activity_on
    string    **参数解释：**
    最后活跃时间。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  commit_email
    string    **参数解释：**
    提交邮箱。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  is_default
    boolean    **参数解释：**
    是否为默认邮箱。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "commit_email": "1@email.com",
  "created_at": "2025-03-27T14:17:11+08:00",
  "id": 21820,
  "is_default": true,
  "last_activity_on": "2025-05-17T00:00:00Z",
  "name": "tr8",
  "state": "active",
  "updated_at": "2025-05-20T15:42:31.351+08:00",
  "username": "ac105e52a4764a4c8f29b306508f016d"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "400",
  "error_msg": "参数异常"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
