# CreateResolveTask

生成解析的短链。一次最多生成100个解析的短链。

- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`POST /v1/aim/resolve-tasks`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --aim_code_type
    required    string    body    生成短链类型。
    
    - group：群发
    - individual：个性化
    
    > 使用动态参数模板时，该字段只能为individual。
  --expiration_time
    required    integer    body    失效时间（天）。aim_code_type为group时，取值范围为1~180；aim_code_type为individual个性化时，取值范围为1~7。
    
    > 失效时间精确到秒，例如参数设置为1，创建时间为2022-07-22 21:10:12，过期时间为2022-07-23 21:10:12。
  --params.[N].cust_flag
    required    string    body    创建解析任务时填写用户唯一标识，手机号码或者任何的唯一标识，唯一标识不超过64个字符。 发送智能信息时则必须填客户的手机号码。样例为：130****0001。
  --resolving_times
    required    integer    body    短链最大解析次数。
    
    >个性化短链只支持最大解析数为1，设置其他值无效。
    >群发短链设置解析次数需要大于等于2。
  --sms_signs.[N]
    required    array<string>    body    短信签名。
  --tpl_id
    required    string    body    智能信息模板ID，由9位数字组成。
  --domain
    optional    string    body    自定义短链域名，由大小写字母和数字组成的二级域名。
    
    > generation_type为2时，此参数为必填。域名需要提前报备，请联系KooMessage运营人员进行域名报备，域名区分生成短码方式，如报备的是标准生成短码方式，则在自定义生成短码时不能使用此域名。
  --generation_type
    optional    string    body    生成短码方式。
    
    - 1：标准
    - 2：自定义
    
    > 默认1，即标准生成短码。
  --params.[N].custom_short_code
    optional    string    body    自定义短码，支持长度为3到10位的数字或大小写字母。样例为：aDC123。
    > 自定义短码时即generation_type为2时，此参数为必填。
  --params.[N].custom_url
    optional    string    body    自定义跳转地址。长度要求不超过256。
    > - 未填时，终端用户点击短信原文中的短链后，跳转智能信息模板H5页
    > - 已填时，终端用户点击短信原文中的短链后，跳转该字段对应的页面，填写时必须为http或https作为前缀
    > - 使用自定义跳转链接功能请联系KooMessage运营人员进行域名备案
    > - 自定义短码时即generation_type为2时不支持自定义跳转链接功能，传入的参数值无效
  --params.[N].dync_params.{*}
    optional    string    body    动态参数。
    
    > 使用动态参数模板时，aim_code_type字段只能为individual。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud KooMessage CreateResolveTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMessage CreateResolveTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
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
        }
      }
    ],
    "resolving_times": 10000,
    "sms_signs": [
      {}
    ],
    "tpl_id": "600000000"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud KooMessage CreateResolveTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    任务ID。
  tpl_id
    string    智能信息模板ID，由9位数字组成。
  sms_signs.[N]
    array<string>    短信签名。
  resolving_times
    integer    用户创建时提交的最大解析次数。
  resolved_times
    integer    实际已解析数量统计。
    
    > 预留字段。
  aim_code_type
    string    智能信息编码类型。
    - group：群发
    - individual：个性化
  domain
    string    自定义短链域名，由大小写字母和数字组成的二级域名。
  expiration_time
    integer    失效时间（天）。
  params.[N].cust_flag
    string    创建解析任务时填写用户唯一标识，手机号码或者任何的唯一标识，唯一标识不超过64个字符。 发送智能信息时则必须填客户的手机号码。样例为：130****0001。
  params.[N].cust_id
    string    租户ID。
  params.[N].dync_params.{*}
    string    动态参数。
  params.[N].custom_url
    string    自定义跳转地址。
    > - 未填时，终端用户点击访问短信原文中的短链，跳转智能信息H5页
    > - 已填时，终端用户点击访问短信原文中的短链，跳转客户填写的链接落地页，填写时必须为http或https作为前缀
  params.[N].aim_url
    string    完整的短链连接地址，通过自己的短信渠道发送时，需要把该短链添加到短信模板中，并确保发送短信时的签名与创建短链时的签名保持一致。样例：km2g.cn/PDiWqc。
  params.[N].aim_code
    string    智能信息编码，样例：PDiWqc。
  params.[N].ext_data
    string    自定义扩展参数。
    
    >预留字段。
  params.[N].result_code
    string    短链申请结果返回码。
    - 0：成功
    - 非0：失败，具体请参见错误码
  params.[N].error_message
    string    短链申请结果错误描述。
  params.[N].generate_date
    string    短链生成时间。样例为：2019-10-12T07:20:50Z。
  params.[N].expire_date
    string    短链到期时间。样例为：2019-10-12T07:20:50Z。
  params.[N].resolved_date
    string    解析时间。样例为：2019-10-12T07:20:50Z。
    
    >预留字段。
  params.[N].resolved_times
    integer    短链实际解析次数。
    
    >预留字段。
  params.[N].custom_short_code
    string    自定义短码，支持长度为3到10位的数字或大小写字母。样例为：aDC123。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "aim_code_type": "group",
  "domain": "km2g.cn",
  "expiration_time": 7,
  "params": [
    {
      "aim_code": "PDARc6",
      "aim_url": "km2g.cn/PDARc6",
      "cust_flag": "131****0000",
      "cust_id": "231724915a62455ca356e10a085c9a23",
      "custom_short_code": null,
      "custom_url": "https://www.xxxx.com",
      "expire_date": "2022-07-25T21:02:44Z",
      "generate_date": "2022-07-18T21:02:44Z",
      "result_code": "0"
    }
  ],
  "resolving_times": 5,
  "sms_signs": [
    "华为云KooMessage"
  ],
  "task_id": "80959fd0-dc23-42e3-9595-59a49ee6cccc",
  "tpl_id": "600000002"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
