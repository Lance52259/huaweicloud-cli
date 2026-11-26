# BatchSendSms

## 典型场景 ##
 SP调用此接口发送短信。
## 接口功能 ##
 该接口用于SP请求短信平台向指定用户发送短信。
## 使用说明 ##
     前提条件
  i.  已在短信平台获取该短信能力开放应用的app_key、app_secret。

    注意事项
  a.  群发短信时，如果“to”参数携带的号码中包含除数字和+之外的其他字符，则无法向该参数携带的所有号码发送短信。如果“to”参数携带的所有号码只包含数字和+，但部分号码不符合号码规则要求，则在响应消息中会通过状态码标识发送失败的号码，不影响其他正常号码的短信发送。号码之间以英文逗号分隔，每个号码最大长度为21位，最多允许携带500个号码。
  b. 本接口支持特殊AK/SK认证。
  c.  X-Sdk-Date不能与发送请求时的本地时间相差太大（15分钟），否则会导致鉴权失败。


- 云服务：SMSApi（SMSApi）
- 接口版本：v1
- 请求方式：`POST /sms/batchSendSms/v1`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Sdk-Date
    required    string    header    AK/SK认证必选，时间格式为：20191115T033655Z
  --extend
    optional    string    formData    扩展参数，在状态报告中会原样返回。
  --from
    optional    string    formData    短信发送方的号码
  --signature
    optional    string    formData    短信签名
  --statusCallback
    optional    string    formData    SP的回调地址
  --templateId
    optional    string    formData    短信模板ID
  --templateParas
    optional    string    formData    短信模板的变量值
  --to
    optional    string    formData    短信接收方的号码
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SMSApi BatchSendSms --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMSApi BatchSendSms --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "formData": {
    "extend": "value",
    "from": "value",
    "signature": "value",
    "statusCallback": "value",
    "templateId": "value",
    "templateParas": "value",
    "to": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SMSApi BatchSendSms --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    错误码
  description
    string    错误描述
  result.[N].createTime
    string    创建时间
  result.[N].from
    string    发送短信号码
  result.[N].originTo
    string    接收短信号码
  result.[N].smsMsgId
    string    短信id
  result.[N].status
    string    短信当前状态
  result.[N].countryId
    string    国家码
  result.[N].total
    integer    短信拆分条数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "000000",
  "description": "Success",
  "result": [
    {
      "countryId": "FR",
      "createTime": "2023-05-05T07:21:30Z",
      "from": "88998899******",
      "originTo": "137****8774",
      "smsMsgId": "77be180f-85dd-4912-9a23-******",
      "status": "000000",
      "total": 2
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
