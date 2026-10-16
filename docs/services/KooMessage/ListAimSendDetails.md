# ListAimSendDetails

根据用户提供的过滤条件查询发送明细列表，包括：发送任务ID、发送手机号码等。

- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`GET /v1/aim/send-details`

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
  --begin_time
    optional    string    query    发送开始时间。格式为：2019-10-12T07:20:50Z。
    
    > 需同时传入end_time才能生效，单独传begin_time不会作为过滤条件。
    >
    > 仅支持查询最近1年内的发送明细。
  --cust_flag
    optional    string    query    创建解析任务时填写用户唯一标识。
    
    > 手机号码或者任何的唯一标识，唯一标识不超过64个字符。发送智能信息时则必须填客户的手机号码。此处为手机号。样例为：130****0001。
  --end_time
    optional    string    query    发送结束时间。格式为：2019-10-12T07:20:50Z。
    
    > 需同时传入begin_time才能生效，单独传end_time不会作为过滤条件。
  --sms_sign
    optional    string    query    签名。
  --task_id
    optional    string    query    任务ID。
  --tpl_id
    optional    string    query    智能信息模板ID。
```

## 请求示例

1. 执行 `hcloud KooMessage ListAimSendDetails --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMessage ListAimSendDetails --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "begin_time": "value",
    "cust_flag": "value",
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "sms_sign": "value",
    "task_id": "value",
    "tpl_id": "value"
  }
}
```

```bash
hcloud KooMessage ListAimSendDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  send_details.[N].msg_id
    string    发送明细的唯一标识ID。
  send_details.[N].task_id
    string    任务ID。
  send_details.[N].task_name
    string    任务名称。
  send_details.[N].tpl_id
    string    智能信息模板ID。
  send_details.[N].tpl_name
    string    智能信息模板名称。
  send_details.[N].cust_flag
    string    创建解析任务时填写用户唯一标识，手机号码或者任何的唯一标识，唯一标识不超过64个字符。发送智能信息时则必须填客户的手机号码。此处为手机号。样例为：130****0001。
  send_details.[N].send_account
    string    发送的目标手机号。
  send_details.[N].send_status
    string    发送状态。
    - success：发送成功 
    - fail：发送失败 
    - sending：发送中
  send_details.[N].send_time
    string    发送时间。
  send_details.[N].receive_time
    string    接收时间。
  send_details.[N].result_code
    string    发送错误码。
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
    "limit": 2,
    "offset": 0,
    "total": 2
  },
  "send_details": [
    {
      "cust_flag": "131****0000",
      "msg_id": "7e52e4fe-ef00-4826-84b6-756446c5cccc_595223901",
      "receive_time": "2022-07-19T14:57:31Z",
      "send_account": "131****0000",
      "send_status": "success",
      "send_time": "2022-07-19T14:57:20Z",
      "task_id": "7cc198c3-91d3-425b-9226-54c27cd7cccc",
      "task_name": "智能信息发送-动态参数",
      "tpl_id": "600000001",
      "tpl_name": "【测试市场案例】参数通知模板"
    },
    {
      "cust_flag": "131****0001",
      "msg_id": "7e52e4fe-ef00-4826-84b6-756446c5cccc_595223902",
      "receive_time": "2022-07-19T14:57:30Z",
      "send_account": "131****0001",
      "send_status": "success",
      "send_time": "2022-07-19T14:57:20Z",
      "task_id": "7cc198c3-91d3-425b-9226-54c27cd7cccc",
      "task_name": "智能信息发送-动态参数",
      "tpl_id": "600000001",
      "tpl_name": "【测试市场案例】参数通知模板"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
