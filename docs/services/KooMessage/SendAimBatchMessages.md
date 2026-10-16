# SendAimBatchMessages

向单个或多个用户发送相同内容的短信。

- 前提条件

1. 已创建短信应用。
2. 已申请短信签名，获取签名通道号。
3. 已申请短信模板，获取模板ID。

- 注意事项

最多允许携带500个号码，每个号码最大长度为21位。

- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`POST /v1/aim/sms/messages`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --template_id
    required    string    body    短信模板ID。
    
    > 可以从“云消息服务KooMessage-管理控制台-短消息配置（国内）-短消息模板管理-模板ID”中获取。
  --template_params.[N]
    required    array<string>    body    短信模板参数，字符串数组，最多20个。
    
    短信模板中的变量类型可以是：短链、电话号码、其他号码（验证码、订单号、密码等）、日期时间、金额、其他（名称、账号、地址等）。
    
    
    数组中参数按短信模板中的变量顺序进行匹配，比如短信模板内容中按顺序有3个变量：${1}、${2}、${3}，其中${1}表示手机号码，${2}表示短链，${3}表示日期，则sms_params传的是：[手机号码, 短链, 日期]。
    
    - 电话号码：长度限制1-15个字符，可以传入手机号、座机号、95或400、800电话等。
    - 其他号码：长度限制1-20个字符，不允许出现手机号、QQ号、微信号、URL等联系方式，仅支持大小写字母和数字组合。
    - 时间：长度限制1-20个字符，日期格式：yyyyMMdd、yyyy-MM-dd、yyyy/MM/dd、yyyy年mm月dd日，时间格式：HH:mm:ss、HH:mm、HH点mm分、HH点mm。如果需要同时指定日期和时间，请在模板中填充两个变量，一个变量传入日期，另一个变量传入时间。
    - 金额：长度限制1-20个字符，仅支持传入能够正常表达金额的数字、小数点或中文，例如壹、贰、叁、肆等，支持传入IP地址，例如：10.1.1.10。￥$等货币符号需要放在模板中，不支持变量传入。
    - 其他：长度限制1-20个字符，可以设置为公司/产品/地址/姓名/内容/账号/会员名等。不允许出现QQ号/微信号（公众号）/手机号/网址/座机号等联系方式。如果确有需要，请将联系方式放入模板中，不允许在传入值中携带“.”（短链参数除外）、“。”、“'”、“<”、“>”、“{”或“}”。否则，可能导致模板变量解析异常。不允许在传入值中携带“.”，即不支持传入IP地址，如变量取值为IP地址，请申请模板时选择变量属性为“金额”。
  --to.[N]
    required    array<string>    body    短信接收方的号码。
    
    所填号码可以不带+86，系统默认添加+86，最多允许携带500个号码。
    
    示例：131****5678，+86155****6666。
  --channel_num
    optional    string    body    短信通道号。
    
    > 模板所属签名的通道号，可以从“云消息服务KooMessage-管理控制台-短消息配置（国内）-短消息签名管理-通道号”中获取。未填写时默认取模板所属签名通道号。
  --extend
    optional    string    body    扩展参数。
    
    在状态报告中会原样返回。
    
    不允许赋空值，不允许携带以下字符：“{”，“}”（即大括号）。
  --signature
    optional    string    body    短信签名名称(暂不支持)。
    
    > 签名名称，必须是已审核通过的，与模板类型一致的签名名称。
    仅在template_id指定的模板类型为通用模板时生效且必填，用于指定在通用模板短信内容前面补充的签名。
  --task_name
    optional    string    body    发送任务名称。
    
    > 不能为空白字符串，允许重复，为空时默认为Task_拼接当前时间值。
```

## 请求示例

1. 执行 `hcloud KooMessage SendAimBatchMessages --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMessage SendAimBatchMessages --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "channel_num": "value",
    "extend": "value",
    "signature": "value",
    "task_name": "value",
    "template_id": "value",
    "template_params": [
      {}
    ],
    "to": [
      {}
    ]
  }
}
```

```bash
hcloud KooMessage SendAimBatchMessages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    任务ID。
  status
    string    任务状态。
    
    - Success：发送成功
    - Failed：发送失败
    
    > 此状态仅代表任务提交状态，不代表智能信息发送结果。用户手机接收智能信息结果请以收到的回执结果为准，也可通过查询智能信息发送明细API获取或登录KooMessage控制台查看。
  result.[N].to
    string    短信接收方的号码。
  result.[N].channel_num
    string    短信发送方的号码。
  result.[N].msg_id
    string    短信的唯一标识。
  result.[N].send_status
    string    短信状态码。
    
    以下举例状态码及其说明，具体处理建议请参考[API错误码](https://support.huaweicloud.com/api-msgsms/sms_05_0050.html)。
    
    - 000000：短信平台处理请求成功
    - E200015：待发送短信数量太大
    - E200028：模板变量校验失败
    - E200029：模板类型校验失败
    - E200030：模板未激活
    - E200031：协议校验失败
    - E200033：模板类型不正确
    - E200041：同一短信内容接收号码重复
  result.[N].create_time
    string    短信资源的创建时间。
    
    即短信平台接收到用户发送短信请求的时间，为UTC时间。
    格式为：yyyy-MM-dd'T'HH:mm:ss'Z'。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "channel_num": "8823060****9",
      "create_time": "2023-08-11T12:11:24",
      "msg_id": "b24f1f03-556e-468e-9fe1-23729b9414d7_72****6",
      "send_status": "000000",
      "to": "+86139274****8"
    },
    {
      "channel_num": "8823060806439",
      "create_time": "2023-08-11T12:11:24",
      "msg_id": "b24f1f03-556e-468e-9fe1-23729b9414d7_****407",
      "send_status": "000000",
      "to": "+861552****978"
    }
  ],
  "status": "Success",
  "task_id": "a914ca57-09cf-4899-af62-f9a****06c3c"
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
