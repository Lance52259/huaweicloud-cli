# ShowNoticeRule

查询事件通知规则。

- 云服务：CAE（CAE）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cae/notice-rules/{{rule_id}}`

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
  --rule_id
    required    string    path    -
```

## 请求示例

```bash
hcloud CAE ShowNoticeRule --cli-profile=profileName --project_id=value --rule_id=value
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
  spec.id
    string    通知规则的唯一标识。
  spec.name
    string    通知名称。
  spec.event_name
    string    触发事件名称。
  spec.scope.type
    string    生效范围的类型。包括environments（对指定环境下所有组件生效），applications（对指定应用下所有组件生效），components（对指定的组件生效）。
  spec.scope.environments.[N]
    array<string>    生效的环境id列表。
  spec.scope.applications.[N]
    array<string>    生效的应用id列表。
  spec.scope.components.[N]
    array<string>    生效的组件id列表。
  spec.trigger_policy.trigger_type
    string    触发类型，accumulative: 累计触发，immediately: 立即触发。
  spec.trigger_policy.period
    integer    触发周期，选择累计触发时需设置该参数，默认单位为s，支持5分钟、20分钟、1小时、4小时、24小时。
  spec.trigger_policy.operator
    string    比较符，支持'>'和'>='。
  spec.trigger_policy.count
    integer    触发次数，选择累计触发时需设置该参数。
  spec.notification.protocol
    string    通知的协议类型，包括短信，邮件，企业微信群消息等。
  spec.notification.endpoint
    string    通知的终端地址。
    email协议，接入点必须是邮件地址。
    sms协议，接入点必须是一个电话号码。
    wechat协议，参考https://support.huaweicloud.com/smn_faq/smn_faq_0027.html获取订阅终端，
    企业微信群消息为SMN服务公测功能，需提交工单申请开通。
  spec.notification.template
    string    通知的模板语言。
    ZH，中文。
    EN，英文。
  spec.enable
    boolean    是否启用。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "api_version": "string",
  "kind": "string",
  "spec": {
    "enable": true,
    "event_name": "string",
    "id": "string",
    "name": "string",
    "notification": {
      "endpoint": "string",
      "protocol": "email",
      "template": "ZH"
    },
    "scope": {
      "applications": [
        "string"
      ],
      "components": [
        "string"
      ],
      "environments": [
        "string"
      ],
      "type": "environments"
    },
    "trigger_policy": {
      "count": 0,
      "operator": "\u003e",
      "period": 300,
      "trigger_type": "accumulative"
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
