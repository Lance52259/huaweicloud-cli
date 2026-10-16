# ListApps

调用此接口查询应用列表。


- 云服务：CloudRTC（CloudRTC）
- 接口版本：v2
- 请求方式：`GET /v2/apps`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --limit
    optional    integer    query    查询结果集数量，此处代表每一页的条数，最小为1，最大为100。默认为100。
  --offset
    optional    integer    query    查询结果起始编号，此处代表分页的页码，默认为0。
  --state
    optional    string    query    应用的状态：
     - ACTIVATION：应用开启
     - DEACTIVATION：应用停用
     - ARREARS：应用欠费
```

## 请求示例

1. 执行 `hcloud CloudRTC ListApps/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudRTC ListApps/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "state": "value"
  }
}
```

```bash
hcloud CloudRTC ListApps/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    app的总数
  apps.[N].app_name
    string    app名称
  apps.[N].app_id
    string    应用id
  apps.[N].state.state
    string    状态
    - ACTIVATION：开启
    - DEACTIVATION：停用
    - ARREARS：欠费
    - DELETED：已删除
  apps.[N].state.update_time
    string    app鉴权的更新时间，形如“2006-01-02T15:04:05.075Z”，时区为：UTC
  apps.[N].scope
    string    RTC覆盖范围。
    
    取值如下：
    
      - DOMESTIC：国内范围。
      - OVERSEA：海外范围。
      - GLOBAL：全球范围。
  apps.[N].tenant_name
    string    账号名
  apps.[N].domain
    string    域名，App对应域名
  apps.[N].create_time
    string    创建时间，形如“2006-01-02T15:04:05.075Z”，时区为：UTC
  apps.[N].authentication.enable
    boolean    开启或关闭URL鉴权
  apps.[N].authentication.expire
    integer    接入RTC建链认证时的signature的有效期。单位：秒。默认300秒。signature由app_key生成
  apps.[N].authentication.app_key
    string    app鉴权秘钥
  apps.[N].authentication.update_time
    string    app鉴权的更新时间，形如“2006-01-02T15:04:05.075Z”，时区为：UTC
  apps.[N].callbacks.push_callback.url
    string    回调通知url地址，url必须以http://或https://开头，需要支持POST调用。
  apps.[N].callbacks.push_callback.auth_key
    string    回调秘钥，主要用于鉴权。如果不设置或者为空，则回调不会增加鉴权头域字段。
  apps.[N].callbacks.push_callback.notify_event_subscription.[N]
    array<string>    订阅云端录制通知消息。
    
    取值如下：
    
    - RECORD_NEW_FILE_START：开始创建新的录制文件。
    
    - RECORD_FILE_COMPLETE：录制文件生成完成。
  apps.[N].callbacks.push_callback.update_time
    string    更新时间，形如“2006-01-02T15:04:05.075Z”，时区为：UTC。
  apps.[N].callbacks.record_callback.url
    string    回调通知url地址，url必须以http://或https://开头，需要支持POST调用。
  apps.[N].callbacks.record_callback.auth_key
    string    回调秘钥，主要用于鉴权。如果不设置或者为空，则回调不会增加鉴权头域字段。
  apps.[N].callbacks.record_callback.notify_event_subscription.[N]
    array<string>    订阅云端录制通知消息。
    
    取值如下：
    
    - RECORD_NEW_FILE_START：开始创建新的录制文件。
    
    - RECORD_FILE_COMPLETE：录制文件生成完成。
  apps.[N].callbacks.record_callback.update_time
    string    更新时间，形如“2006-01-02T15:04:05.075Z”，时区为：UTC。
  apps.[N].auto_record_mode.mode
    string    录制模式。
    - AUTO_RECORD_OFF：关闭自动录制。
    - AUTO_INDIVIDUAL_RECORD：开启单流自动录制，此时record_rule_id必须非空。
  apps.[N].auto_record_mode.record_rule_id
    string    录制规则id。
  apps.[N].auto_record_mode.update_time
    string    更新时间，形如“2006-01-02T15:04:05.075Z”，时区为：UTC。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apps": [
    {
      "app_id": "123456789abcdefghijklmno",
      "app_name": "example",
      "authentication": {
        "app_key": "12345ABCDEF12345",
        "enable": true,
        "expire": 300,
        "update_time": "2020-07-26T07:03:05.075Z"
      },
      "auto_record_mode": {
        "mode": "AUTO_RECORD_OFF",
        "update_time": "2020-07-26T07:53:05.075Z"
      },
      "callbacks": {
        "push_callback": {
          "auth_key": "",
          "update_time": "",
          "url": ""
        },
        "record_callback": {
          "auth_key": "78912374ae8cdb38",
          "update_time": "2020-07-26T07:53:05.075Z",
          "url": "http://mydomain.com"
        }
      },
      "create_time": "2020-07-26T07:03:05.075Z",
      "domain": "123456789abcdefghijklmno.rtc.huawei.com",
      "scope": "DOMESTIC",
      "state": {
        "state": "ACTIVATION",
        "update_time": "2020-07-26T07:03:05.075Z"
      },
      "tenant_name": "hwstaff_pub_videortc"
    }
  ],
  "count": 1
}
```
### 错误响应示例（HTTP 400）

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
