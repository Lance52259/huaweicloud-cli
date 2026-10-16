# UpdateRecordCallback

调用此接口配置增值（录制）事件上报回调。

当任务发生订阅了的事件时，通过该接口配置的回调地址通知。

回调格式参考/customer-record-notify-url定义。


- 云服务：CloudRTC（CloudRTC）
- 接口版本：v2
- 请求方式：`PUT /v2/apps/{{app_id}}/record-callback`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --app_id
    required    string    path    应用id
  --url
    required    string    body    回调通知url地址，url必须以http://或https://开头，需要支持POST调用。
  --auth_key
    optional    string    body    回调秘钥，主要用于鉴权
```

## 请求示例

1. 执行 `hcloud CloudRTC UpdateRecordCallback/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudRTC UpdateRecordCallback/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "auth_key": "value",
    "url": "value"
  },
  "path": {
    "app_id": "value"
  }
}
```

```bash
hcloud CloudRTC UpdateRecordCallback/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  app_id
    string    应用id
  record_callback.url
    string    回调通知url地址，url必须以http://或https://开头，需要支持POST调用。
  record_callback.auth_key
    string    回调秘钥，主要用于鉴权。如果不设置或者为空，则回调不会增加鉴权头域字段。
  record_callback.notify_event_subscription.[N]
    array<string>    订阅云端录制通知消息。
    
    取值如下：
    
    - RECORD_NEW_FILE_START：开始创建新的录制文件。
    
    - RECORD_FILE_COMPLETE：录制文件生成完成。
  record_callback.update_time
    string    更新时间，形如“2006-01-02T15:04:05.075Z”，时区为：UTC。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_id": "123456789abcdefghijklmno",
  "record_callback": {
    "auth_key": "78912374ae8cdb38",
    "notify_event_subscription": [
      "RECORD_NEW_FILE_START",
      "RECORD_FILE_COMPLETE",
      "RTC_USER_ROLE_CHANGED",
      "RTC_AUDIO_STREAM_OPEN",
      "RTC_AUDIO_STREAM_CLOSE",
      "RTC_VIDEO_STREAM_OPEN",
      "RTC_VIDEO_STREAM_CLOSE"
    ],
    "update_time": "2020-07-26T07:53:05.075Z",
    "url": "http://mydomain.com"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "RTC.00001003",
  "error_msg": "InvalidParameterValue"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "RTC.00001003",
  "error_msg": "InvalidParameterValue"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "RTC.00002xxx",
  "error_msg": "InternalError"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
