# BatchDeleteAlertNoticeConfig

批量删除告警通知

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/waf/alert/batch-delete`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    required    string    header    语言，默认值为en-us。zh-cn（中文）/en-us（英文）
  --enterpriseProjectId
    required    string    query    **参数解释：**
    企业项目ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --alert_notice_configs.[N].id
    optional    string    body    **参数解释：**
    告警id，用于唯一标识一条告警通知配置，id请查看”查询告警通知配置“接口
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

```bash
hcloud WAF BatchDeleteAlertNoticeConfig --cli-profile=profileName --project_id=value --X-Language=value --enterpriseProjectId=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  alert_notice_configs.[N].id
    string    **参数解释：**
    告警id，用于唯一标识一条告警通知配置
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  alert_notice_configs.[N].enabled
    boolean    **参数解释：**
    是否开启告警，控制该告警通知配置的启用/禁用状态
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  alert_notice_configs.[N].topic_urn
    string    **参数解释：**
    通知模板，关联用于发送告警通知的SMN主题URN
    查询可使用的主题，通过 云日志服务的“查询SMN主题”接口，返回体中的"topic_urn"字段
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  alert_notice_configs.[N].sendfreq
    integer    **参数解释：**
    通知频率，控制告警通知的发送间隔
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  alert_notice_configs.[N].local
    string    **参数解释：**
    地区，指定告警通知的语言或地域相关配置
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  alert_notice_configs.[N].times
    integer    **参数解释：**
    通知频率（补充说明，与sendfreq协同控制告警发送频次）
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  alert_notice_configs.[N].name
    string    **参数解释：**
    告警名称，用于标识告警通知配置的名称
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  alert_notice_configs.[N].notice_class
    string    **参数解释：**
    告警类型，区分不同场景的告警（如防护规则触发、资源异常等）
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  alert_notice_configs.[N].nearly_expired_time
    integer    **参数解释：**
    提前通知天数，针对过期类告警提前发送通知的天数
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  alert_notice_configs.[N].is_all_enterprise_project
    boolean    **参数解释：**
    是否所有企业项目，标识该告警配置是否适用于所有企业项目
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  alert_notice_configs.[N].description
    string    **参数解释：**
    描述，对告警通知配置的补充说明
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  alert_notice_configs.[N].prefer_html
    boolean    预留参数，可忽略
  alert_notice_configs.[N].threat.[N]
    array<string>    告警的事件类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "alert_notice_configs": [
    {
      "id": "alert_notice_configs_id"
    }
  ]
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
