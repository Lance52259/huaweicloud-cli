# CreateAlertNoticeConfig

创建告警通知

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/waf/alert`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    required    string    header    **参数解释：**
    语言，默认值为en-us。zh-cn（中文）/en-us（英文）
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    zh-cn
  --Content-Type
    required    string    query    **参数解释：**
    内容类型
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    application/json;charset=utf8
  --enterpriseProjectId
    required    string    query    **参数解释：**
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目ID。若需要查询当前用户所有企业项目绑定的资源信息，请传参all_granted_eps。
    **约束限制：**
    不涉及
    **取值范围：**
     - 0：代表default企业项目
     - all_granted_eps：代表所有企业项目
     - 其它企业项目ID：长度为36个字符
    
    **默认取值：**
    0
  --enabled
    required    boolean    body    **参数解释：**
    功能启用状态：true表示启用当前配置，false表示禁用。
    **约束限制：**
    不涉及
    **取值范围：**
    - true
    - false
    
    **默认取值：**
    true
  --is_all_enterprise_project
    required    boolean    body    **参数解释：**
    是否所有企业项目，标识该告警配置是否适用于所有企业项目
    **约束限制：**
    不涉及
    **取值范围：**
    - true
    - false
    
    **默认取值：**
    true
  --local
    required    string    body    **参数解释：**
    地区，指定告警通知的语言或地域相关配置
    **约束限制：**
    不涉及
    **取值范围：**
    - zh-cn
    - en-us
    
    **默认取值：**
    不涉及
  --name
    required    string    body    **参数解释：**
    告警名称，用于标识告警通知配置的名称
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --notice_class
    required    string    body    **参数解释：**
    告警类型，区分不同场景的告警（如防护规则触发、资源异常等）
    **约束限制：**
    不涉及
    **取值范围：**
    - threat_alert_notice：威胁告警通知 
    - cert_alert_notice：证书告警通知,
    - rule_alert_notice：规则告警通知,
    - cname_ip_alert_notice：域名 / IP 告警通知
    
    **默认取值：**
    不涉及
  --prefer_html
    required    boolean    body    **参数解释：**
    预留参数，默认为false
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    false
  --topic_urn
    required    string    body    **参数解释：**
    通知模板，关联用于发送告警通知的SMN主题URN,通过“消息通知服务”获取
    查询可使用的主题，通过 云日志服务的“查询SMN主题”接口，返回体中的"topic_urn"字段
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --description
    optional    string    body    **参数解释：**
    描述，对告警通知配置的补充说明
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --nearly_expired_time
    optional    integer    body    **参数解释：**
    提前通知天数，针对过期类告警提前发送通知的天数
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --rule_type.[N]
    optional    array<string>    body    **参数解释：**
    指定需要告警的规则类型，["all"]表示所有规则类型。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    all
  --sendfreq
    optional    integer    body    **参数解释：**
    通间间隔,单位为分钟。当通知类型为防护事件时,该参数表示在该时间间隔内,攻击次数等于或者大于设定阈值时,将发送告警通知,支持的值:5、15、30、60、120、360、720、1440;当通知类型为证书到期时,该参数表示每隔多长时间发送一次告警通知,支持的值为1440、10080(单位为分钟)。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --threat.[N]
    optional    array<string>    body    **参数解释：**
    威胁类型范围：指定需要告警的威胁类型，如["all"]表示所有威胁
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    all
  --times
    optional    integer    body    **参数解释：**
    当通知类型为防护事件时,需要填写该参数。在该时间间隔内,当攻击次数大于或等于您设置的阈值时才会发送告警通知
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

1. 执行 `hcloud WAF CreateAlertNoticeConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF CreateAlertNoticeConfig --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "enabled": true,
    "is_all_enterprise_project": true,
    "local": "value",
    "name": "value",
    "nearly_expired_time": 1,
    "notice_class": "value",
    "prefer_html": true,
    "rule_type": [
      {}
    ],
    "sendfreq": 1,
    "threat": [
      {}
    ],
    "times": 1,
    "topic_urn": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "Content-Type": "value",
    "X-Auth-Token": "value",
    "enterpriseProjectId": "value"
  }
}
```

```bash
hcloud WAF CreateAlertNoticeConfig --cli-profile=profileName --cli-jsonInput=request.json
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
    integer    时间间隔，单位为分钟。当通知类型为防护事件时，该参数表示在该时间间隔内，攻击次数等于或者大于设定阈值时，将发送告警通知，支持的值：5、15、30、60、120、360、720、1440；当通知类型为证书到期时，该参数表示每隔多长时间发送一次告警通知，支持的值1天、1周（需要转换成分钟）。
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
  "id": "85b8db31f300427cbba62ba8b33cf263",
  "is_all_enterprise_project": true,
  "locale": "zh-cn",
  "name": "test",
  "notice_class": "threat_alert_notice",
  "sendfreq": 30,
  "times": 1,
  "topic_urn": "urn:smn:cn-north-7:550500b49078408682d0d4f7d923f3e1:ces_lgs_test"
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
