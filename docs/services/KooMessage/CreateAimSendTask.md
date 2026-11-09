# CreateAimSendTask

根据客户的参数发送任务名称、智能信息模板ID等进行智能信息发送。一次最多发送100个智能信息。

- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`POST /v1/aim/send-tasks`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --resolve_task.aim_code_type
    required    string    body    智能信息编码类型。
    - individual：个性化
  --resolve_task.expiration_time
    required    integer    body    失效时间（天）。aim_code_type为individual个性化时，取值范围为1~7。
    
    > 失效时间精确到秒，例如参数设置为1，创建时间为2022-07-22 21:10:12，过期时间为2022-07-23 21:10:12。
  --resolve_task.params.[N].cust_flag
    required    string    body    创建解析任务时填写用户唯一标识，手机号码或者任何的唯一标识，唯一标识不超过64个字符。 发送智能信息时则必须填客户的手机号码。样例为：130****0001。
  --resolve_task.resolve_times
    required    integer    body    短链的最大解析次数。
    
    > 个性化短链只支持最大解析数为1，设置其他值无效
  --resolve_task.tpl_id
    required    string    body    智能信息模板ID，由9位数字组成。
  --sms_channel.channel_number
    required    string    body    短信通道号。
    
    > 必须与另外三个字段sms_tpl_id、sms_sign、sms_app_name相匹配，这些字段信息可以从“云消息服务KooMessage-管理控制台-短信配置-短信签名管理-通道号”中获取。
  --sms_channel.sms_app_name
    required    string    body    短信应用名称。
    
    > 必须与另外三个字段channel_number、sms_sign、sms_tpl_id相匹配，这些字段信息可以从“云消息服务KooMessage-管理控制台-短信配置-短信模板管理-所属应用”中获取。
  --sms_channel.sms_sign
    required    string    body    短信签名。
    
    > 必须与另外三个字段channel_number、sms_tpl_id、sms_app_name相匹配，这些字段信息可以从“云消息服务KooMessage-管理控制台-短信配置-短信模板管理-所属签名”中获取。
  --sms_channel.sms_tpl_id
    required    string    body    短信模板ID。
    
    > 必须与另外三个字段channel_number、sms_sign、sms_app_name相匹配，这些字段信息可以从“云消息服务KooMessage-管理控制台-短信配置-短信模板管理-模板ID”中获取。
  --task_name
    required    string    body    智能信息发送任务名称。
    
    > 不能为空白字符串。
  --resolve_task.domain
    optional    string    body    自定义短链域名，由大小写字母和数字组成的二级域名。
    
     > 自定义短码即generation_type为2时，此参数为必填。域名需要提前报备，请联系KooMessage运营人员进行域名报备，域名区分生成短码方式，如报备的是标准生成短码方式，则在自定义生成短码时不能使用此域名。
  --resolve_task.generation_type
    optional    string    body    生成短码方式。
    
    - 1：标准
    - 2：自定义
    
    > 默认1，即标准生成短码。
  --resolve_task.params.[N].custom_short_code
    optional    string    body    自定义短码，支持长度为3到10位的数字或大小写字母。样例为：aDC123。
    > 自定义短码时即generation_type为2时，此参数为必填。
  --resolve_task.params.[N].custom_url
    optional    string    body    自定义跳转地址。长度要求不超过2048。
    > - 未填时，终端用户点击短信原文中的短链后，跳转智能信息模板H5页
    > - 已填时，终端用户点击短信原文中的短链后，跳转该字段对应的页面，填写时必须为http或https作为前缀
    > - 使用自定义跳转链接功能请联系KooMessage运营人员进行域名备案
    > - 自定义短码时即generation_type为2时不支持自定义跳转链接功能，传入的参数值无效
  --resolve_task.params.[N].dync_params.{*}
    optional    string    body    动态参数。
    
    > 使用动态参数模板时，aim_code_type字段只能为individual。
  --resolve_task.params.[N].sms_params.[N]
    optional    array<string>    body    短信模板参数。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud KooMessage CreateAimSendTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMessage CreateAimSendTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "resolve_task": {
      "aim_code_type": "group",
      "domain": "km2n.cn",
      "expiration_time": 7,
      "generation_type": "string",
      "params": [
        {
          "cust_flag": "130****0001",
          "custom_short_code": "abc12",
          "custom_url": "https://www.xxxx.com",
          "dync_params": {
            "{*}": "value"
          },
          "sms_params": [
            {}
          ]
        }
      ],
      "resolve_times": 10000,
      "tpl_id": "600000000"
    },
    "sms_channel": {
      "channel_number": "600000000",
      "sms_app_name": "APaas",
      "sms_sign": "华为云",
      "sms_tpl_id": "6000002"
    },
    "task_name": "短信发送"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud KooMessage CreateAimSendTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_name
    string    智能信息发送任务名称。
  sms_channel.channel_number
    string    短信通道号。
    
    > 必须与另外三个字段sms_tpl_id、sms_sign、sms_app_name相匹配，这些字段信息可以从“云消息服务KooMessage-管理控制台-短信配置-短信签名管理-通道号”中获取。
  sms_channel.sms_tpl_id
    string    短信模板ID。
    
    > 必须与另外三个字段channel_number、sms_sign、sms_app_name相匹配，这些字段信息可以从“云消息服务KooMessage-管理控制台-短信配置-短信模板管理-模板ID”中获取。
  sms_channel.sms_sign
    string    短信签名。
    
    > 必须与另外三个字段channel_number、sms_tpl_id、sms_app_name相匹配，这些字段信息可以从“云消息服务KooMessage-管理控制台-短信配置-短信模板管理-所属签名”中获取。
  sms_channel.sms_app_name
    string    短信应用名称。
    
    > 必须与另外三个字段channel_number、sms_sign、sms_tpl_id相匹配，这些字段信息可以从“云消息服务KooMessage-管理控制台-短信配置-短信模板管理-所属应用”中获取。
  resolve_task.tpl_id
    string    智能信息模板ID，由9位数字组成。
  resolve_task.resolve_times
    integer    短链的最大解析次数。
  resolve_task.aim_code_type
    string    智能信息编码类型。
    - group：群发
    - individual：个性化
  resolve_task.generation_type
    string    生成短码方式。
    
    - 1：标准
    - 2：自定义
  resolve_task.domain
    string    自定义短链域名，由大小写字母和数字组成的二级域名。
    
    > 当生成类型为自定义生成短码时必填
  resolve_task.expiration_time
    integer    失效时间（天）。
  resolve_task.params.[N].cust_flag
    string    创建解析任务时填写用户唯一标识，手机号码或者任何的唯一标识，唯一标识不超过64个字符。 发送智能信息时则必须填客户的手机号码。样例为：130****0001。
  resolve_task.params.[N].dync_params.{*}
    string    动态参数。
    
    > 使用动态参数模板时，aim_code_type字段只能为individual。
  resolve_task.params.[N].custom_url
    string    自定义跳转地址。长度要求不超过2048。
    > - 未填时，终端用户点击短信原文中的短链后，跳转智能信息模板H5页
    > - 已填时，终端用户点击短信原文中的短链后，跳转该字段对应的页面，填写时必须为http或https作为前缀
    > - 使用自定义跳转链接功能请联系KooMessage运营人员进行域名备案
    > - 自定义短码时即generation_type为2时不支持自定义跳转链接功能，传入的参数值无效
  resolve_task.params.[N].custom_short_code
    string    自定义短码，支持长度为3到10位的数字或大小写字母。样例为：aDC123。
    > 自定义短码时即generation_type为2时，此参数为必填。
  resolve_task.params.[N].sms_params.[N]
    array<string>    短信模板参数。
  task_id
    string    任务ID。
  task_state
    string    任务状态。
    
    - Success：发送成功
    - Failed：发送失败
    
    > 此状态仅代表任务提交状态，不代表智能信息发送结果。用户手机接收智能信息结果请以收到的回执结果为准，也可通过查询智能信息发送明细API获取或登录KooMessage控制台查看。
  creation_time
    string    创建时间。样例：2019-10-12T07:20:50.522Z。
  submission_count
    integer    提交的手机号码总数。
  send_count
    integer    发送数量。
  resolve_count
    integer    智能信息解析成功的手机号码总数。
  support_resolve_count
    integer    支持智能信息解析的手机号码总数。
    
    >通过API发送的智能信息任务不做解析能力判断，返回-1作为标识。
  failed_short_chains.[N].cust_flag
    string    创建解析任务时填写用户唯一标识，手机号码或者任何的唯一标识，唯一标识不超过64个字符。 发送智能信息时则必须填客户的手机号码。样例为：130****0001。
  failed_short_chains.[N].cust_id
    string    租户ID。
  failed_short_chains.[N].dync_params.{*}
    string    动态参数。
  failed_short_chains.[N].custom_url
    string    自定义跳转地址。
    > - 未填时，终端用户点击访问短信原文中的短链，跳转智能信息H5页
    > - 已填时，终端用户点击访问短信原文中的短链，跳转客户填写的链接落地页，填写时必须为http或https作为前缀
  failed_short_chains.[N].aim_url
    string    完整的短链连接地址，通过自己的短信渠道发送时，需要把该短链添加到短信模板中，并确保发送短信时的签名与创建短链时的签名保持一致。样例：km2g.cn/PDiWqc。
  failed_short_chains.[N].aim_code
    string    智能信息编码，样例：PDiWqc。
  failed_short_chains.[N].ext_data
    string    自定义扩展参数。
    
    >预留字段。
  failed_short_chains.[N].result_code
    string    短链申请结果返回码。
    - 0：成功
    - 非0：失败，具体请参见错误码
  failed_short_chains.[N].error_message
    string    短链申请结果错误描述。
  failed_short_chains.[N].generate_date
    string    短链生成时间。样例为：2019-10-12T07:20:50Z。
  failed_short_chains.[N].expire_date
    string    短链到期时间。样例为：2019-10-12T07:20:50Z。
  failed_short_chains.[N].resolved_date
    string    解析时间。样例为：2019-10-12T07:20:50Z。
    
    >预留字段。
  failed_short_chains.[N].resolved_times
    integer    短链实际解析次数。
    
    >预留字段。
  failed_short_chains.[N].custom_short_code
    string    自定义短码，支持长度为3到10位的数字或大小写字母。样例为：aDC123。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "creation_time": "2022-07-19T14:37:34.00Z",
  "failed_short_chains": [],
  "resolve_count": 0,
  "resolve_task": {
    "aim_code_type": "individual",
    "expiration_time": 7,
    "generation_type": "1",
    "params": [
      {
        "cust_flag": "131****0000",
        "custom_short_code": null,
        "custom_url": "https://www.xxxx.com"
      }
    ],
    "resolve_times": 1,
    "tpl_id": "600000001"
  },
  "send_count": 1,
  "sms_channel": {
    "channel_number": "8822053111111",
    "sms_app_name": "KooMessage",
    "sms_sign": "华为云KooMessage",
    "sms_tpl_id": 15010661
  },
  "submission_count": 1,
  "task_id": "c3d7659d-06b0-4fa0-9eed-9225389ecccc",
  "task_name": "智能信息发送",
  "task_state": "Success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
