# CheckCallNumberInConf

通过该接口查询号码，是否在会议中

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v2/mms/ncms/conferences/online/check-callnumber-in-conf`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --call_number
    required    string    query    呼叫号码
```

## 请求示例

```bash
hcloud Meeting CheckCallNumberInConf --cli-profile=profileName --X-Access-Token=value --call_number=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  in_conf
    boolean    是否在会议中
  conf_id
    string    会议id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "conf_id": "969647670",
  "in_conf": true
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MMC.000000003",
  "error_msg": "Invalid parameter"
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
  "error_code": "MMC.000000002",
  "error_msg": "Internal error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
