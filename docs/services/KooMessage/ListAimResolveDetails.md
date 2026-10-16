# ListAimResolveDetails

根据用户提供的过滤条件查询个性化解析明细，包括：发送任务ID、发送手机号码等。

- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`GET /v1/aim/resolve-details`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    required    integer    query    每页显示的条目数量。
  --offset
    required    integer    query    偏移量，表示从此偏移量开始查询，offset大于等于0。
    
    >为提高查询效率，offset+limit须小于等于10000，超出范围查询为空。
  --aim_url
    optional    string    query    智能信息短链，通过自己的短信渠道发送时，需要把该短链添加到短信模板中，并确保发送短信时的签名与创建短链时的签名保持一致。
  --begin_time
    optional    string    query    短链创建开始时间。格式为：2019-10-12T07:20:50Z。
    
    > 需同时传入end_time才能生效，单独传begin_time不会作为过滤条件。缺省：查询最近二十四小时数据。
    >
    > 仅支持查询最近1年内创建的短链。
  --cust_flag
    optional    string    query    创建解析任务时填写用户唯一标识，手机号码或者任何的唯一标识，唯一标识不超过64个字符。发送智能信息时则必须填客户的手机号码。此处为手机号。样例为：130****0001。
  --end_time
    optional    string    query    短链创建结束时间。格式为：2019-10-12T07:20:50Z。
    
    > 需同时传入begin_time才能生效，单独传end_time不会作为过滤条件。缺省：查询最近二十四小时数据。
  --resolved_status
    optional    string    query    解析状态。
    - success：解析成功 
    - fail：解析失败 
    - unresolved：未解析
  --sms_sign
    optional    string    query    签名。
  --task_id
    optional    string    query    解析任务ID或者发送任务ID。
  --task_name
    optional    string    query    任务名称。
  --tpl_id
    optional    string    query    智能信息模板ID。
  --tpl_name
    optional    string    query    智能信息模板名称。
```

## 请求示例

1. 执行 `hcloud KooMessage ListAimResolveDetails --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMessage ListAimResolveDetails --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "aim_url": "value",
    "begin_time": "value",
    "cust_flag": "value",
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "resolved_status": "value",
    "sms_sign": "value",
    "task_id": "value",
    "task_name": "value",
    "tpl_id": "value",
    "tpl_name": "value"
  }
}
```

```bash
hcloud KooMessage ListAimResolveDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resolve_details.[N].resolve_id
    string    解析详情唯一标识ID。
  resolve_details.[N].task_id
    string    任务ID。
  resolve_details.[N].task_name
    string    任务名称。
  resolve_details.[N].send_account
    string    发送的用户名。
  resolve_details.[N].tpl_id
    string    智能信息模板ID。
  resolve_details.[N].tpl_name
    string    智能信息模板名称。
  resolve_details.[N].cust_flag
    string    创建解析任务时填写用户唯一标识，手机号码或者任何的唯一标识，唯一标识不超过64个字符。发送智能信息时则必须填客户的手机号码。此处为手机号。样例为：130****0001。
  resolve_details.[N].aim_url
    string    智能信息短链，通过自己的短信渠道发送时，需要把该短链添加到短信模板中，并确保发送短信时的签名与创建短链时的签名保持一致。
  resolve_details.[N].result_code
    string    短链申请结果返回码。
    - 0：成功
    - 非0：失败，具体请参见错误码。
  resolve_details.[N].generate_date
    string    短链生成时间。样例为：2019-10-12T07:20:50Z。
  resolve_details.[N].expire_date
    string    短链到期时间。样例为：2019-10-12T07:20:50Z。
  resolve_details.[N].resolved_time
    string    解析时间。样例为：2019-10-12T07:20:50Z。
  resolve_details.[N].resolved_status
    string    解析状态。
    - success：解析成功
    - fail：解析失败
    - unresolved：未解析
  page_info.offset
    integer    偏移量，表示从此偏移量开始查询，offset大于等于0。
  page_info.limit
    integer    每页显示的条目数量。
  page_info.total
    integer    总条数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "limit": 1,
    "offset": 0,
    "total": 18
  },
  "resolve_details": [
    {
      "aim_url": "km2g.cn/MzNkNP",
      "cust_flag": "131****0000",
      "expire_date": "2022-07-26T08:44:04Z",
      "generate_date": "2022-07-19T08:44:04Z",
      "resolve_id": "29ae28ea-0300-4da1-8e54-6c91319fcccc",
      "resolved_status": "success",
      "resolved_time": "2022-07-19T08:44:31Z",
      "result_code": "0",
      "send_account": "myaccount",
      "task_id": "bf04fc77-12c8-408f-a584-cf3d3e91cccc",
      "task_name": "ZF2",
      "tpl_id": "600000001",
      "tpl_name": "【测试】参数通知模板"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
