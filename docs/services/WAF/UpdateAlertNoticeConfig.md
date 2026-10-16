# UpdateAlertNoticeConfig

更新告警通知配置

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`PUT /v2/{{project_id}}/waf/alert/{{alert_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    required    string    header    zh-cn/en-us
  --alert_id
    required    string    path    告警通知id
  --name
    required    string    body    告警通知名称
  --notice_class
    required    string    body    通知类型  
     - threat_alert_notice: 防护事件  
     - cert_alert_notice: 证书到期
  --topic_urn
    required    string    body    主题URN，通过消息通知服务获取，查询可使用的主题，通过 云日志服务的“查询SMN主题”接口，返回体中的"topic_urn"字段
  --enabled
    optional    boolean    body    是否开启 
     - false: 不开启 
     - true: 开启
  --is_all_enterprise_project
    optional    boolean    body    是否是所有企业项目
  --locale
    optional    string    body    语言 
     - zh-cn：中文 
     - en-us
  --nearly_expired_time
    optional    integer    body    提前通知天数，通知类型为证书到期通知需要填写该参数
  --sendfreq
    optional    integer    body    时间间隔，单位为分钟。当通知类型为防护事件时，该参数表示在该时间间隔内，攻击次数等于或者大于设定阈值时，将发送告警通知，支持的值：5、15、30、60、120、360、720、1440；当通知类型为证书到期时，该参数表示每隔多长时间发送一次告警通知，支持的值为1440、10080（单位为分钟）。
  --threat.[N]
    optional    array<string>    body    事件类型
  --times
    optional    integer    body    当通知类型为防护事件时，需要填写该参数。在该时间间隔内，当攻击次数大于或等于您设置的阈值时才会发送告警通知
```

## 请求示例

1. 执行 `hcloud WAF UpdateAlertNoticeConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF UpdateAlertNoticeConfig --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "enabled": true,
    "is_all_enterprise_project": true,
    "locale": "value",
    "name": "value",
    "nearly_expired_time": 1,
    "notice_class": "value",
    "sendfreq": 1,
    "threat": [
      {}
    ],
    "times": 1,
    "topic_urn": "value"
  },
  "path": {
    "alert_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud WAF UpdateAlertNoticeConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    ID
  name
    string    告警通知名称
  enabled
    boolean    是否开启 
     - false: 不开启 
     - true: 开启
  topic_urn
    string    主题
  sendfreq
    integer    时间间隔，单位为分钟。当通知类型为防护事件时，该参数表示在该时间间隔内，攻击次数等于或者大于设定阈值时，将发送告警通知，支持的值：5、15、30、60、120、360、720、1440；当通知类型为证书到期时，该参数表示每隔多长时间发送一次告警通知，支持的值为1440、10080（单位为分钟）。
  locale
    string    语言
  times
    integer    当通知类型为防护事件时，需要填写该参数。在该时间间隔内，当攻击次数大于或等于您设置的阈值时才会发送告警通知
  threat.[N]
    array<string>    事件类型
  prefer_html
    boolean    预留参数，可忽略
  notice_class
    string    通知类型
  nearly_expired_time
    integer    提前通知天数
  is_all_enterprise_project
    boolean    是否是所有企业项目
  enterprise_project_id
    string    企业项目ID
  update_time
    integer    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "enabled": true,
  "enterprise_project_id": "0",
  "id": "7a19ee86a7dc43f0b12093decb795096",
  "is_all_enterprise_project": true,
  "locale": "zh-cn",
  "name": "demo",
  "nearly_expired_time": 60,
  "notice_class": "cert_alert_notice",
  "prefer_html": false,
  "sendfreq": 10080,
  "threat": [],
  "times": 1,
  "topic_urn": "urn:smn:cn-north-7:550500b49078408682d0d4f7d923f3e1:ces_zyh_test"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
