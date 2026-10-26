# ValidateHttpsInfoV2

判断用户使用 https 上传/下载代码时输入的用户名和密码是否合法。

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`POST /v2/user/{{iam_user_uuid}}/validate-https-info`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --iam_user_uuid
    required    string    path    用户iam_user_uuid
  --pwd
    required    string    body    https密码
```

## 请求示例

```bash
hcloud CodeArtsRepo ValidateHttpsInfoV2/v3 --cli-profile=profileName --iam_user_uuid=value --pwd=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
  "result": "verificationPassed",
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
