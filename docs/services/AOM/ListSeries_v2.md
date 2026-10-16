# ListSeries

该接口用于查询系统当前可监控的时间序列列表，可以指定时间序列命名空间、名称、维度、所属资源的编号（格式为：resType_resId），分页查询的起始位置和返回的最大记录条数。

- 云服务：AOM（AOM）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/series`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    string    query    用于限制本次返回的结果数据条数。
    取值范围(0,1000]，默认值为1000。
  --offset
    optional    string    query    分页查询起始位置，为非负整数。
  --series.[N].namespace
    required    string    body    时间序列命名空间。取值范围：PAAS.CONTAINER、PAAS.NODE、PAAS.SLA、PAAS.AGGR、CUSTOMMETRICS等。PAAS.CONTAINER：应用时间序列命名空间；PAAS.NODE：节点时间序列命名空间；PAAS.SLA：SLA时间序列命名空间；PAAS.AGGR：集群时间序列命名空间；CUSTOMMETRICS：自定义时间序列命名空间。
  --series.[N].dimensions.[N].name
    optional    string    body    维度名称。
  --series.[N].dimensions.[N].value
    optional    string    body    维度取值。
  --series.[N].metric_name
    optional    string    body    时间序列名称，名称长度取值范围为1~255个字符。取值范围：AOM提供的基础时间序列名称，cpuUsage、cpuCoreUsed等：cpuUsage：cpu使用率；cpuCoreUsed：cpu内核占用；用户上报的自定义时间序列名称。
```

## 请求示例

1. 执行 `hcloud AOM ListSeries/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOM ListSeries/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "series": [
      {
        "dimensions": [
          {
            "name": "value",
            "value": "value"
          }
        ],
        "metric_name": "value",
        "namespace": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": "value",
    "offset": "value"
  }
}
```

```bash
hcloud AOM ListSeries/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  series.[N].namespace
    string    命名空间。
  series.[N].dimensions.[N].name
    string    维度名称。
  series.[N].dimensions.[N].value
    string    维度取值。
  series.[N].metric_name
    string    时间序列名称。
  series.[N].unit
    string    时间序列单位。
  series.[N].dimension_value_hash
    string    时间序列哈希值。
  meta_data.count
    integer    当前返回结果条数。
  meta_data.offset
    integer    下一个开始的标记，用于分页，null表示无更多数据。
  meta_data.total
    integer    总条数。
  meta_data.nextToken
    integer    偏移量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "meta_data": {
    "count": 1,
    "nextToken": 0,
    "offset": null,
    "total": 1
  },
  "series": [
    {
      "dimension_value_hash": null,
      "dimensions": [
        {
          "name": "appName",
          "value": "appValue"
        }
      ],
      "metric_name": "cpuUsage",
      "namespace": "PAAS.CONTAINER",
      "unit": "Percent"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AOM.04007101",
  "error_msg": "Invalid namespace",
  "error_type": "BAD_REQUEST",
  "trace_id": ""
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
