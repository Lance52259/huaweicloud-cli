# ShowOrgRes

企业管理员查询所属企业的资源使用信息。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/mmc/management/orgRes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
```

## 请求示例

```bash
hcloud Meeting ShowOrgRes --cli-profile=profileName --X-Access-Token=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  usedRecStorage
    number    企业管理员查询所属企业的资源使用信息。
  usedAccountsCount
    integer    当前已用的会议并发数量。
  usedLiveCount
    integer    当前已用的直播推流资源。
  confCount
    integer    当前已用的直播推流资源。
  confLength
    integer    当日会议总时长。
  activeAttendeeCount
    integer    当日活跃用户数。
  totalAttendeeCount
    integer    当日总与会人数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "activeAttendeeCount": "5",
  "confCount": "1",
  "confLength": "45",
  "totalAttendeeCount": "5",
  "usedAccountsCount": "5",
  "usedLiveCount": "0",
  "usedRecStorage": "0.0"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MMC.111070001",
  "error_msg": "CONF_BAD_REQUEST"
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
