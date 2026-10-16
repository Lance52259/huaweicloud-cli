# CreateAnonymousAuthRandom

该接口用于匿名用户入会鉴权。请求根据会议ID和密码鉴权，返回鉴权随机数（可以根据该随机数获取匿名用户信息、会议信息等）。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/mmc/management/conferences/anonymous/auth`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Password
    required    string    header    会议密码。
  --conferenceID
    required    string    query    会议ID。
```

## 请求示例

```bash
hcloud Meeting CreateAnonymousAuthRandom --cli-profile=profileName --X-Password=value --conferenceID=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  siteUrl
    string    下一跳URL。
  random
    string    鉴权随机数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "random": "974235333136972",
  "siteUrl": "https://117.78.2.254:443/conferences"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MMC.111070005",
  "error_msg": "CONF_DATA_NOT_FOUND"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "MMC.118000001",
  "error_msg": "USER_TOKEN_AUTH_FAILED"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "MMC.11070003",
  "error_msg": "CONF_EXCEPTION"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
