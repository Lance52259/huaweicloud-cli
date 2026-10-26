# BatchUpdateChildNickNames

拥有te_admin角色的用户可以更新其他用户的昵称

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`PUT /v4/domain/child-users`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --users.[N].nick_name
    required    string    body    用户昵称
  --users.[N].user_id
    required    string    body    用户id
```

## 请求示例

```bash
hcloud ProjectMan BatchUpdateChildNickNames --cli-profile=profileName --users.[N].nick_name=value --users.[N].user_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.00000001",
  "error_msg": "参数错误"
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
