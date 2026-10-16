# ShowTransactionDetail

查询某条URL跟踪视图详情。

- 云服务：APM（APM）
- 接口版本：v1
- 请求方式：`POST /v1/apm2/openapi/transaction/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-business-id
    required    integer    header    应用id。
  --end_time
    required    string    body    结束时间。
  --start_time
    required    string    body    开始时间。
  --tx_name
    required    string    body    事务名称。
```

## 请求示例

1. 执行 `hcloud APM ShowTransactionDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APM ShowTransactionDetail --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "end_time": "value",
    "start_time": "value",
    "tx_name": "value"
  }
}
```

```bash
hcloud APM ShowTransactionDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tx_node_list.[N].tx_node_id
    string    节点id。
  tx_node_list.[N].tx_node_name
    string    节点名称。
  tx_node_list.[N].tx_node_type
    string    节点类型。
  tx_line_list.[N].tx_from_node
    string    开始节点。
  tx_line_list.[N].tx_to_node
    string    结束节点。
  tx_line_list.[N].invoke_count
    integer    调用次数。
  tx_line_list.[N].rt
    number    平均响应时间。
  tx_line_list.[N].error_count
    integer    错误数。
  tx_line_list.[N].type
    string    类型。
  tx_line_list.[N].direction
    string    指向。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tx_line_list": [
    {
      "direction": "out",
      "error_count": 0,
      "invoke_count": 364,
      "rt": 28.065934065934066,
      "tx_from_node": "54",
      "tx_to_node": "48",
      "type": "HttpClient"
    },
    {
      "direction": "out",
      "error_count": 0,
      "invoke_count": 359,
      "rt": 18.08635097493036,
      "tx_from_node": "48",
      "tx_to_node": "Elasticsearch:11.108.246.171:9200,11.108.246.24:9200,11.108.246.47:9200",
      "type": "EsRestClient"
    },
    {
      "direction": "out",
      "error_count": 0,
      "invoke_count": 365,
      "rt": 49.87123287671233,
      "tx_from_node": "295",
      "tx_to_node": "54",
      "type": "HttpClient"
    },
    {
      "direction": "out",
      "error_count": 0,
      "invoke_count": 48,
      "rt": 2.3541666666666665,
      "tx_from_node": "54",
      "tx_to_node": "11.108.242.168:3306:apm2_region",
      "type": "Mysql"
    },
    {
      "direction": "in",
      "error_count": 0,
      "invoke_count": 359,
      "rt": 19.220055710306408,
      "tx_from_node": "54",
      "tx_to_node": "48",
      "type": "Url"
    },
    {
      "direction": "in",
      "error_count": 0,
      "invoke_count": 365,
      "rt": 50.92876712328767,
      "tx_from_node": "user",
      "tx_to_node": "295",
      "type": "Url"
    },
    {
      "direction": "in",
      "error_count": 0,
      "invoke_count": 364,
      "rt": 29.354395604395606,
      "tx_from_node": "295",
      "tx_to_node": "54",
      "type": "Url"
    },
    {
      "direction": "out",
      "error_count": 0,
      "invoke_count": 58,
      "rt": 0.5862068965517241,
      "tx_from_node": "295",
      "tx_to_node": "11.108.243.78:3306:apm2_cmdb",
      "type": "Mysql"
    }
  ],
  "tx_node_list": [
    {
      "tx_env_id": 48,
      "tx_node_id": "48",
      "tx_node_name": "apm-api:cn-east-204-az1",
      "tx_node_type": "env"
    },
    {
      "tx_env_id": null,
      "tx_node_id": "11.108.243.78:3306:apm2_cmdb",
      "tx_node_name": "11.108.243.78:3306:apm2_cmdb",
      "tx_node_type": "Mysql"
    },
    {
      "tx_env_id": null,
      "tx_node_id": "user",
      "tx_node_name": "user",
      "tx_node_type": "user"
    },
    {
      "tx_env_id": 295,
      "tx_node_id": "295",
      "tx_node_name": "lubanops-api:cn-east-204",
      "tx_node_type": "env"
    },
    {
      "tx_env_id": null,
      "tx_node_id": "11.108.242.168:3306:apm2_region",
      "tx_node_name": "11.108.242.168:3306:apm2_region",
      "tx_node_type": "Mysql"
    },
    {
      "tx_env_id": 54,
      "tx_node_id": "54",
      "tx_node_name": "apm-front:cn-east-204",
      "tx_node_type": "env"
    },
    {
      "tx_env_id": null,
      "tx_node_id": "Elasticsearch:11.108.246.171:9200,11.108.246.24:9200,11.108.246.47:9200",
      "tx_node_name": "Elasticsearch:11.108.246.171:9200,11.108.246.24:9200,11.108.246.47:9200",
      "tx_node_type": "EsRestClient"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
