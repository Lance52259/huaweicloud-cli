# ShowPrivateKeyVerify

检验私钥是否有拉取代码的权限

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`POST /v1/users/sshkey/privatekey/verify`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --private_key
    required    string    body    私钥
  --repository_uuid
    required    string    body    仓库UUID(由CreateRepository接口返回)
```

## 请求示例

```bash
hcloud CodeArtsRepo ShowPrivateKeyVerify/v3 --cli-profile=profileName --private_key=value --repository_uuid=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error.code
    string    错误码
  error.message
    string    错误信息
  result
    string    响应结果
  status
    string    响应状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
