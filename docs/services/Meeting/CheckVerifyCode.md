# CheckVerifyCode

该接口提供校验验证码，服务器收到请求，返回结果。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`PUT /v1/usg/acs/verifycode/check`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --code
    required    string    body    验证码。
  --user
    required    string    body    必须和发送验证码时带的用户身份信息相同。
```

## 请求示例

```bash
hcloud Meeting CheckVerifyCode --cli-profile=profileName --code=value --user=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  token
    string    访问token字符串。
  expire
    integer    过期时间，单位：秒。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "expire": 180,
  "token": "Sm7jODx4lZolwX6rxTszRTiEBB7sb8B50"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
