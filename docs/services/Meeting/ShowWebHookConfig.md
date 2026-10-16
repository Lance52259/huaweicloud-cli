# ShowWebHookConfig

该接口用于管理员查询企业事件订阅配置信息。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/mmc/management/webhook/link-config`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --corpId
    optional    string    query    企业ID。按企业注册回调时需要填写。
  --spId
    optional    string    query    SP ID。多租户场景下，按SP注册回调时需要填写。
```

## 请求示例

```bash
hcloud Meeting ShowWebHookConfig --cli-profile=profileName --X-Access-Token=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  returnCode
    integer    结果码。
  returnDesc
    string    结果描述。
  id
    string    订阅配置记录ID。
  subscriberId
    string    订阅ID。
  url
    string    订阅url。
  status
    integer    事件推送状态。
    * 0：已启用
    * 1：未启动
    * 2：已锁定
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "b958adc3639b11ecb310e97279c39e66",
  "status": 1,
  "subscriberId": "12345678",
  "url": "https://meeting.huaweicloud.com"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MMC.111071061",
  "error_msg": "PARAMETER_VERIFIED_FAIL"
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
