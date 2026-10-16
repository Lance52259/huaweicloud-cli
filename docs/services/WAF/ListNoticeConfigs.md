# ListNoticeConfigs

查询告警通知配置

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/waf/alerts`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    **参数解释：**
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目ID。若需要查询当前用户所有企业项目绑定的资源信息，请传参all_granted_eps。
    **约束限制：**
    不涉及
    **取值范围：**
     - 0：代表default企业项目
     - all_granted_eps：代表所有企业项目
     - 其它企业项目ID：长度为36个字符
    
    **默认取值：**
    0
```

## 请求示例

```bash
hcloud WAF ListNoticeConfigs --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    配置的告警通知总数量
  items.[N].id
    string    ID
  items.[N].name
    string    告警通知名称
  items.[N].enabled
    boolean    是否开启 
     - false: 不开启 
     - true: 开启
  items.[N].topic_urn
    string    主题
  items.[N].sendfreq
    integer    时间间隔，单位为分钟。当通知类型为防护事件时，该参数表示在该时间间隔内，攻击次数等于或者大于设定阈值时，将发送告警通知，支持的值：5、15、30、60、120、360、720、1440；当通知类型为证书到期时，该参数表示每隔多长时间发送一次告警通知，支持的值1天、1周（需要转换成分钟）。
  items.[N].locale
    string    语言
  items.[N].times
    integer    当通知类型为防护事件时，需要填写该参数。在该时间间隔内，当攻击次数大于或等于您设置的阈值时才会发送告警通知
  items.[N].threat.[N]
    array<string>    事件类型
  items.[N].prefer_html
    boolean    预留参数，可忽略
  items.[N].notice_class
    string    通知类型
  items.[N].nearly_expired_time
    integer    提前通知天数
  items.[N].is_all_enterprise_project
    boolean    是否是所有企业项目
  items.[N].enterprise_project_id
    string    企业项目ID
  items.[N].update_time
    integer    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "enabled": true,
      "enterprise_project_id": "0",
      "id": "753231205d474fa78655760c8dbd9e6f",
      "is_all_enterprise_project": true,
      "locale": "zh-cn",
      "name": "test-demo33",
      "nearly_expired_time": 60,
      "notice_class": "cert_alert_notice",
      "prefer_html": false,
      "sendfreq": 10080,
      "threat": [],
      "times": 1,
      "topic_urn": "urn:smn:cn-north-7:550500b49078408682d0d4f7d923f3e1:ces_zyh_test",
      "update_time": 1664347553944
    }
  ],
  "total": 1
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
