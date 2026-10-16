# ShowAimMsgTemplateDetail

该接口用于用户获取已创建的短信模板详情。

- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`GET /v1/sms/templates/{{template_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --template_id
    required    string    path    短信模板ID。
```

## 请求示例

```bash
hcloud KooMessage ShowAimMsgTemplateDetail --cli-profile=profileName --template_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  template_id
    string    模板ID。
  template_name
    string    模板名称。
  create_time
    string    创建时间。
  template_type
    string    模板类型。
  app_id
    string    应用ID。
  app_name
    string    应用名称。
  signature_id
    string    签名ID。
  template_content
    string    模板内容。
  template_desc
    string    申请描述。
  has_variable
    string    是否有变量。
  flow_status
    string    流程状态。
  status
    string    模板状态。
  universal_template
    integer    是否是通用模板。
  urge_status
    string    催审状态。
  urge_time
    string    催审时间。
  urge_desc
    string    催审描述。
  review_desc
    string    审批描述。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_id": "707b236a-b58b-41fc-b552-****eaaa19af",
  "app_name": "NewOPACCOUNT082",
  "create_time": "2023-08-08 06:14:56",
  "flow_status": "Reviewing",
  "has_variable": "Yes",
  "review_desc": null,
  "signature_id": "65ba0c56-aa84-4e68-86a7-****62c50707",
  "status": "Normal",
  "template_content": "尊敬的华为云会员，详情请咨询4000-955**** ${1} ",
  "template_desc": "模板测试",
  "template_id": "1512***3",
  "template_name": "模板测试AAB",
  "template_type": "PROMOTION_TYPE",
  "universal_template": null,
  "urge_desc": null,
  "urge_status": "NO",
  "urge_time": null
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
