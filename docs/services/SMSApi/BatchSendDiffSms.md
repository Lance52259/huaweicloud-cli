# BatchSendDiffSms

发送分批短信

- 云服务：SMSApi（SMSApi）
- 接口版本：v1
- 请求方式：`POST /sms/batchSendDiffSms/v1`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Sdk-Date
    required    string    header    AK/SK认证必选，时间格式为：20191115T033655Z
  --extend
    optional    string    body    扩展参数
  --from
    optional    string    body    短信发送方的号码
  --smsContent.[N].signature
    optional    string    body    短信签名
  --smsContent.[N].templateId
    optional    string    body    短信模板ID
  --smsContent.[N].templateParas.[N]
    optional    array<string>    body    短信模板的变量值列表
  --smsContent.[N].to.[N]
    optional    array<string>    body    群发短信接收方的号码
  --statusCallback
    optional    string    body    SP的回调地址，用于单条接收短信状态报告
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SMSApi BatchSendDiffSms --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMSApi BatchSendDiffSms --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "extend": "any text",
    "from": "8823031633187",
    "smsContent": [
      {
        "signature": "华为云",
        "templateId": "79948563bcba4e49aa6f2ba7f******",
        "templateParas": [
          {}
        ],
        "to": [
          {}
        ]
      }
    ],
    "statusCallback": "https://demo.callback.huawei.com"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SMSApi BatchSendDiffSms --cli-profile=profileName --cli-jsonInput=request.json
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
