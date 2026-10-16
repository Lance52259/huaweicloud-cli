# ShowRegionInfoOfMeeting

该接口用于查询会议所在区域的IP和域名。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/mmc/management/conferences/region/info`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --conferenceID
    required    string    query    会议ID。
    > 创建会议时返回的conferenceID。不是vmrConferenceID。
```

## 请求示例

```bash
hcloud Meeting ShowRegionInfoOfMeeting --cli-profile=profileName --conferenceID=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  regionIP
    string    会议所在区域的公网IP地址。
  regionUrl
    string    会议所在区域的公网域名。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "regionIP": "100.94.23.40",
  "regionUrl": "r1.meeting.huaweicloud.com"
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
