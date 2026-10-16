# ListRiskItems

查询资源风险实例风险项

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/get-risk-items`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --datastore_type
    required    string    query    数据库类型
  --limit
    optional    integer    query    每页记录数，默认20。
  --offset
    optional    integer    query    开始查询的偏移量，默认0
  --page
    optional    integer    query    页码，默认1；待废弃，不建议使用，page和offset同时存在使用offset
```

## 请求示例

1. 执行 `hcloud DAS ListRiskItems --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListRiskItems --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "datastore_type": "value",
    "limit": 1,
    "offset": 1,
    "page": 1
  }
}
```

```bash
hcloud DAS ListRiskItems --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  datastore_type
    string    数据库类型
  items.[N].metric_code
    string    指标码
  items.[N].threshold
    number    阈值
  items.[N].unit
    string    单位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "datastore_type": "mysql",
  "items": [
    {
      "metric_code": "sys001_cpu_usage",
      "threshold": 86,
      "unit": "%"
    },
    {
      "metric_code": "sys044_sell_disk_usage",
      "threshold": 7,
      "unit": "%"
    },
    {
      "metric_code": "sys010_mem_usage",
      "threshold": 10,
      "unit": "%"
    },
    {
      "metric_code": "rds098_replication_delay",
      "threshold": 0,
      "unit": "s"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
