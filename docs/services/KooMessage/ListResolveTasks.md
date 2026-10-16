# ListResolveTasks

创建解析任务后，客户可以查询解析任务状态信息。

通过模板ID等过滤条件，查询解析任务列表。

如需查询明细，建议使用查询解析明细接口。

- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`GET /v1/aim/resolve-tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --aim_url
    optional    string    query    完整的短链连接地址。样例：km2g.cn/PDiWqc。
  --begin_time
    optional    string    query    智能信息解析任务创建开始时间。格式为：2019-10-12T07:20:50.522Z。
    
    > 需同时传入end_time才能生效，单独传begin_time不会作为过滤条件。
    >
    > 若不填，则默认查询24小时内创建的解析任务。
    >
    > 仅支持查询最近1年内创建的解析任务。
  --cust_flag
    optional    string    query    创建解析任务时填写用户唯一标识，手机号码或者任何的唯一标识，唯一标识不超过64个字符。 发送智能信息时则必须填客户的手机号码。样例为：130****0001。
  --end_time
    optional    string    query    智能信息解析任务创建结束时间。格式为：2019-10-12T07:20:50.522Z。
    
    > 需同时传入begin_time才能生效，单独传end_time不会作为过滤条件。
    >
    > 若不填，则默认查询24小时内创建的解析任务。
  --limit
    optional    integer    query    每页显示的条目数量。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，offset大于等于0。
    
    >为提高查询效率，offset+limit须小于等于10000，超出范围查询为空。
  --task_id
    optional    string    query    解析任务ID。
  --task_name
    optional    string    query    任务名称。
  --tpl_id
    optional    string    query    智能信息模板ID。
  --tpl_name
    optional    string    query    智能信息模板名称。
```

## 请求示例

1. 执行 `hcloud KooMessage ListResolveTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMessage ListResolveTasks --skeleton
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
    "task_id": "value",
    "task_name": "value",
    "tpl_id": "value",
    "tpl_name": "value"
  }
}
```

```bash
hcloud KooMessage ListResolveTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resolve_tasks.[N].task_id
    string    任务ID。
  resolve_tasks.[N].task_name
    string    任务名称。
  resolve_tasks.[N].tpl_id
    string    智能信息模板ID，由9位数字组成。
  resolve_tasks.[N].sms_signs.[N]
    array<string>    短信签名。
  resolve_tasks.[N].resolving_times
    integer    用户创建时提交的最大解析次数。
  resolve_tasks.[N].resolved_times
    integer    实际已解析数量统计。
  resolve_tasks.[N].aim_code_type
    string    智能信息编码类型。
    - group：群发
    - individual：个性化
  resolve_tasks.[N].domain
    string    自定义短链域名，由大小写字母和数字组成的二级域名。
  resolve_tasks.[N].expiration_time
    integer    失效时间（天）。
  resolve_tasks.[N].params.[N].cust_flag
    string    创建解析任务时填写用户唯一标识，手机号码或者任何的唯一标识，唯一标识不超过64个字符。 发送智能信息时则必须填客户的手机号码。样例为：130****0001。
  resolve_tasks.[N].params.[N].cust_id
    string    租户ID。
  resolve_tasks.[N].params.[N].dync_params.{*}
    string    动态参数。
  resolve_tasks.[N].params.[N].custom_url
    string    自定义跳转地址。
    > - 未填时，终端用户点击访问短信原文中的短链，跳转智能信息H5页
    > - 已填时，终端用户点击访问短信原文中的短链，跳转客户填写的链接落地页，填写时必须为http或https作为前缀
  resolve_tasks.[N].params.[N].aim_url
    string    完整的短链连接地址，通过自己的短信渠道发送时，需要把该短链添加到短信模板中，并确保发送短信时的签名与创建短链时的签名保持一致。样例：km2g.cn/PDiWqc。
  resolve_tasks.[N].params.[N].aim_code
    string    智能信息编码。样例：PDiWqc。
  resolve_tasks.[N].params.[N].ext_data
    string    自定义扩展参数。
    
    >预留字段。
  resolve_tasks.[N].params.[N].result_code
    string    短链申请结果返回码。
    - 0：成功
    - 非0：失败，具体请参见错误码
  resolve_tasks.[N].params.[N].error_message
    string    短链申请结果错误描述。
  resolve_tasks.[N].params.[N].generate_date
    string    短链生成时间。样例为：2019-10-12T07:20:50。
  resolve_tasks.[N].params.[N].expire_date
    string    短链到期时间。样例为：2019-10-12T07:20:50。
  resolve_tasks.[N].params.[N].resolved_date
    string    解析时间。样例为：2019-10-12T07:20:50。
  resolve_tasks.[N].params.[N].resolved_times
    integer    短链实际解析次数。
    
    > 预留字段。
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
    "total": 80
  },
  "resolve_tasks": [
    {
      "aim_code_type": "individual",
      "domain": "km2g.cn",
      "expiration_time": 7,
      "params": [
        {
          "aim_code": "PDiWqc",
          "aim_url": "km2g.cn/PDiWqc",
          "cust_flag": "131****0001",
          "cust_id": "231724915a62455ca356e10a085ccccc",
          "custom_url": "https://www.xxxx.com",
          "dync_params": {
            "param1": "参数1",
            "param2": "参数2",
            "param3": "参数3",
            "param4": "参数4"
          },
          "error_message": "-",
          "expire_date": "2022-07-25T21:00:56",
          "generate_date": "2022-07-18T21:00:56",
          "resolved_date": "2022-07-21T11:43:00",
          "result_code": "0"
        }
      ],
      "resolved_times": 1,
      "resolving_times": 1,
      "sms_signs": [
        "华为云KooMessage"
      ],
      "task_id": "30d6db9b-cc8a-4dc9-a314-d80d3fd0dbea",
      "task_name": "ZF2",
      "tpl_id": "600000001"
    },
    {
      "aim_code_type": "individual",
      "domain": "km2g.cn",
      "expiration_time": 7,
      "params": [
        {
          "aim_code": "PDeag3",
          "aim_url": "km2g.cn/PDeag3",
          "cust_flag": "131****0000",
          "cust_id": "231724915a62455ca356e10a085ccccc",
          "custom_url": "https://www.xxxx.com",
          "dync_params": {
            "param1": "参数1",
            "param2": "参数2",
            "param3": "参数3",
            "param4": "参数4"
          },
          "error_message": "-",
          "expire_date": "2022-07-25T21:00:56",
          "generate_date": "2022-07-18T21:00:56",
          "result_code": "0"
        }
      ],
      "resolved_times": 0,
      "resolving_times": 1,
      "sms_signs": [
        "华为云KooMessage"
      ],
      "task_id": "30d6db9b-cc8a-4dc9-a314-d80d3fd0dbea",
      "task_name": "ZFJ1",
      "tpl_id": "600000001"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
