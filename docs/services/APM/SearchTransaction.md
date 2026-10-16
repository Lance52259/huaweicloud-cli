# SearchTransaction

查询当前被调用的URL跟踪视图列表。

- 云服务：APM（APM）
- 接口版本：v1
- 请求方式：`POST /v1/apm2/openapi/transaction/search`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-business-id
    required    integer    header    应用id。
  --business_id
    required    integer    body    应用id。
  --end_time
    required    string    body    结束时间。
  --page_no
    required    integer    body    页码。
  --region
    required    string    body    region英文名称。
  --start_time
    required    string    body    开始时间。
  --env_id
    optional    integer    body    环境id。
  --page_size
    optional    integer    body    每页数量。
  --request_id
    optional    string    body    上次请求的id。
```

## 请求示例

1. 执行 `hcloud APM SearchTransaction --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APM SearchTransaction --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "business_id": 1,
    "end_time": "value",
    "env_id": 1,
    "page_no": 1,
    "page_size": 1,
    "region": "value",
    "request_id": "value",
    "start_time": "value"
  }
}
```

```bash
hcloud APM SearchTransaction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tx_item_list.[N].app_name
    string    组件名称。
  tx_item_list.[N].env_name
    string    环境名称。
  tx_item_list.[N].tx_display_name
    string    事务显示名称。
  tx_item_list.[N].business_id
    integer    应用id。
  tx_item_list.[N].env_id
    integer    环境id。
  tx_item_list.[N].app_id
    integer    组件id。
  tx_item_list.[N].tx_name
    string    事务名称。
  tx_item_list.[N].invoke_count
    integer    调用次数。
  tx_item_list.[N].total_time
    integer    总耗时。
  tx_item_list.[N].error_count
    integer    错误次数。
  latest_time
    integer    最后响应时间。
  total_count
    integer    总数据条数。
  result_id
    string    请求id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "latest_time": 1667455260000,
  "result_id": "7776f9f2-0294-4305-a291-fc359802bf19",
  "total_count": 1,
  "tx_item_list": [
    {
      "app_id": 175,
      "app_name": "lubanops-api",
      "business_id": 6,
      "env_id": 295,
      "env_name": "cn-east-204",
      "error_count": 0,
      "invoke_count": 369,
      "total_time": 19025,
      "tx_display_name": "/apm2/api/view/trace/v1/span-search : POST",
      "tx_name": "3"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
