# ListAimSendReports

查询智能信息发送报表。

- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`POST /v1/aim/send-reports`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --begin_time
    optional    string    body    开始时间。格式为：2022-05-01T00:00:00Z。
  --end_time
    optional    string    body    结束时间。格式为：2022-05-01T00:00:00Z。
  --limit
    optional    integer    body    每页显示的条目数量。
  --offset
    optional    integer    body    偏移量，表示从此偏移量开始查询，offset大于等于0。
    
    > 为提高查询效率，offset+limit须小于等于10000，超出范围查询为空。
  --report_type
    optional    string    body    报表类型。
    
    - 1：日报表
    - 2：月报表
    
    > 若不填，默认是1，即查询日报表。
  --tpl_id
    optional    string    body    智能信息模板ID。
  --tpl_name
    optional    string    body    智能信息模板名称。
```

## 请求示例

1. 执行 `hcloud KooMessage ListAimSendReports --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMessage ListAimSendReports --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "begin_time": "value",
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "report_type": "value",
    "tpl_id": "value",
    "tpl_name": "value"
  }
}
```

```bash
hcloud KooMessage ListAimSendReports --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    响应码。
  message
    string    响应信息。
  data.data_list.[N].report_time
    string    报表日期时间。
  data.data_list.[N].tpl_id
    string    智能信息模板ID。
  data.data_list.[N].tpl_name
    string    智能信息模板名称。
  data.data_list.[N].submission_count
    integer    提交号码总数量。
  data.data_list.[N].support_resolve_count
    integer    支持解析数量。
    
    > 此数据不包括通过API发送的智能信息任务。
  data.data_list.[N].send_count
    integer    发送数量。
  data.data_list.[N].send_success_count
    integer    成功发送数量。
  data.data_list.[N].resolve_success_count
    integer    成功解析数量。
  data.page_info.offset
    integer    偏移量，表示从此偏移量开始查询，offset大于等于0。
  data.page_info.limit
    integer    每页显示的条目数量。
  data.page_info.total
    integer    总条数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "data_list": [
      {
        "report_time": "2022-07-15",
        "resolve_success_count": 0,
        "send_count": 0,
        "send_success_count": 0,
        "submission_count": 4,
        "support_resolve_count": 3,
        "tpl_id": "600000005",
        "tpl_name": "【惠游重庆】入境欢迎-测试"
      }
    ],
    "page_info": {
      "limit": 2,
      "offset": 1,
      "total": 1
    }
  },
  "message": "success",
  "status": "200"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
