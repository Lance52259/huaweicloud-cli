# UpdateHttpsPasswordSetting

修改https的验证方式

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`PUT /v4/user/https-password-setting`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --https_clone_iam_auth
    required    string    body    **参数解释：**
    是否用https的认证方式 true,false。
    **取值范围：**
    字符串长度不少于1，不超过1000。
```

## 请求示例

```bash
hcloud CodeArtsRepo UpdateHttpsPasswordSetting/v4 --cli-profile=profileName --https_clone_iam_auth=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    **参数解释：**
    是否用https的认证方式 true,false。
    **取值范围：**
    字符串长度不少于1，不超过1000。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"success"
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
