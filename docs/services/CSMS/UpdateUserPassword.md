# UpdateUserPassword

修改用户密码

- 云服务：CSMS（CSMS）
- 接口版本：v1
- 请求方式：`POST /v1/csms/users/change-password`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --old_password
    required    string    body    旧密码。
  --password
    required    string    body    新密码。
```

## 请求示例

```bash
hcloud CSMS UpdateUserPassword --cli-profile=profileName --old_password=value --password=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  user_id
    string    用户id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "user_id": "20210621095935811-5E16-6B3060..."
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
