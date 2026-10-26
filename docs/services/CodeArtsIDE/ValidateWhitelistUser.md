# ValidateWhitelistUser

是否白名单用户

- 云服务：CodeArtsIDE（CodeArtsIDE）
- 接口版本：v1
- 请求方式：`POST /v1/config/users/check`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --user_id
    required    string    body    用户Id
```

## 请求示例

```bash
hcloud CodeArtsIDE ValidateWhitelistUser --cli-profile=profileName --user_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    boolean    返回值
  status
    string    状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": true,
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
