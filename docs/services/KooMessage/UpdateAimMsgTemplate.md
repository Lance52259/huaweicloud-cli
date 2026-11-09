# UpdateAimMsgTemplate

该接口用于用户修改短信模板信息，目前仅支持审核不通过的短信模板重新修改。

- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`PUT /v1/sms/templates/{{template_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --template_id
    required    string    path    短信模板ID。
  --signature_id
    required    string    body    签名ID。
  --template_content
    required    string    body    模板内容。
  --template_name
    required    string    body    模板名称。
  --variable_attributes.[N].variable_index
    required    integer    body    参数索引。
  --variable_attributes.[N].variable_type
    required    string    body    参数类型。PHONE：电话号码，NEWTEXT：解析标识，CHARDIGIT：其他号码(如验证码、订单号、密码等)，DATETIME：日期时间，MONEY：金额，TEXT：其他。
  --app_id
    optional    string    body    应用ID，默认取签名所属的应用ID。
  --template_desc
    optional    string    body    模板描述。
  --template_type
    optional    string    body    模板类型。默认取所属签名的签名类型。PROMOTION_TYPE：营销类，NOTIFY_TYPE：通知类。
  --universal_template
    optional    string    body    是否为通用模板(暂不支持通用模板)。0：非通用模板，1：通用模板。
  --variable_attributes.[N].variable_desc
    optional    string    body    参数描述。变量类型为TEXT（其他）时必填。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud KooMessage UpdateAimMsgTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMessage UpdateAimMsgTemplate --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "app_id": "81a72bf6-8555-4bd3-87c3-40faf821e36b",
    "signature_id": "ccdb9fe4-f1a8-4fcb-9aa5-29e03a55f174",
    "template_content": "尊敬的华为云会员，详情请咨询4000-955-988 ${1} ",
    "template_desc": "string",
    "template_name": "KooMessage",
    "template_type": "NOTIFY_TYPE",
    "universal_template": "0",
    "variable_attributes": [
      {
        "variable_desc": "string",
        "variable_index": 0,
        "variable_type": "PHONE"
      }
    ]
  },
  "path": {
    "template_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud KooMessage UpdateAimMsgTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  template_id
    string    模板ID。
  template_name
    string    模板名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "template_id": "1512***3",
  "template_name": "模板测试AAB"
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
