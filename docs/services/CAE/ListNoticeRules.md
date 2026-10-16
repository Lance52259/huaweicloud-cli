# ListNoticeRules

查询事件通知规则列表。

- 云服务：CAE（CAE）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cae/notice-rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Enterprise-Project-ID
    optional    string    header    企业项目ID。 
    - 创建环境时，环境会绑定企业项目ID。     
    - 最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。    
    - 该字段不传（或传为字符串“0”）时，则查询默认企业项目下的资源。
    
    > 关于企业项目ID的获取及企业项目特性的详细信息，请参见《[企业管理服务用户指南](https://support.huaweicloud.com/usermanual-em/zh-cn_topic_0126101490.html)》。
```

## 请求示例

```bash
hcloud CAE ListNoticeRules --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  api_version
    string    API版本，固定值“v1”，该值不可修改。
  kind
    string    API类型，固定值“NoticeRule”，该值不可修改。
  items.[N].id
    string    通知规则的唯一标识。
  items.[N].name
    string    通知名称。
  items.[N].event_name
    string    触发事件名称。
  items.[N].scope.type
    string    生效范围的类型。包括environments（对指定环境下所有组件生效），applications（对指定应用下所有组件生效），components（对指定的组件生效）。
  items.[N].scope.environments.[N]
    array<string>    生效的环境id列表。
  items.[N].scope.applications.[N]
    array<string>    生效的应用id列表。
  items.[N].scope.components.[N]
    array<string>    生效的组件id列表。
  items.[N].trigger_policy.trigger_type
    string    触发类型，accumulative: 累计触发，immediately: 立即触发。
  items.[N].trigger_policy.period
    integer    触发周期，选择累计触发时需设置该参数，默认单位为s，支持5分钟、20分钟、1小时、4小时、24小时。
  items.[N].trigger_policy.operator
    string    比较符，支持'>'和'>='。
  items.[N].trigger_policy.count
    integer    触发次数，选择累计触发时需设置该参数。
  items.[N].notification.protocol
    string    通知的协议类型，包括短信，邮件，企业微信群消息等。
  items.[N].notification.endpoint
    string    通知的终端地址。
    email协议，接入点必须是邮件地址。
    sms协议，接入点必须是一个电话号码。
    wechat协议，参考https://support.huaweicloud.com/smn_faq/smn_faq_0027.html获取订阅终端，
    企业微信群消息为SMN服务公测功能，需提交工单申请开通。
  items.[N].notification.template
    string    通知的模板语言。
    ZH，中文。
    EN，英文。
  items.[N].enable
    boolean    是否启用。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"api_version\": \"v1\",\n  \"kind\": \"NoticeRule\",\n  \"items\": [\n    {\n      \"id\": \"133da017-423c-4e1c-80be-8c8c71c9b84e\",\n      \"name\": \"test\",\n      \"event_name\": \"Started\",\n      \"scope\": {\n        \"type\": \"environments\",\n        \"environments\": [\n          \"f3c12180-b34a-42d8-bb5a-12ba0a6b579e\"\n        ]\n      },\n      \"trigger_policy\": {\n        \"trigger_type\": \"immediately\"\n      },\n      \"notification\": {\n        \"protocol\": \"email\",\n        \"endpoint\": \"123@example.com\"\n      },\n      \"enable\": true\n    }\n  ]\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
