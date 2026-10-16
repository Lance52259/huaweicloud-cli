# BatchSendDiffSms

发送分批短信

- 云服务：SMSApi（SMSApi）
- 接口版本：v1
- 请求方式：`POST /sms/batchSendDiffSms/v1`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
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

1. 执行 `hcloud SMSApi BatchSendDiffSms --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMSApi BatchSendDiffSms --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "extend": "value",
    "from": "value",
    "smsContent": [
      {
        "signature": "value",
        "templateId": "value",
        "templateParas": [
          {}
        ],
        "to": [
          {}
        ]
      }
    ],
    "statusCallback": "value"
  }
}
```

```bash
hcloud SMSApi BatchSendDiffSms --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
