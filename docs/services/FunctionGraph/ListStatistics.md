# ListStatistics

租户函数统计信息。

返回三类的统计信息，函数格式和大小使用情况包括配额和使用量，流量报告。
通过查询参数filter可以进行过滤，查询参数period可以指定返回的时间段。

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/fgs/functions/statistics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --filter
    required    string    query    参数过滤器。
    monitor_data: 查询统计信息。
    monthly_report：查询月度统计信息。
  --limit
    optional    string    query    本次查询最大返回的数据条数，最大值500，默认值100
  --marker
    optional    string    query    本次查询起始位置，默认值0
  --option
    optional    string    query    月度统计的维度，filter参数取值为monthly_report时才生效。
    当取值不在以上范围时，默认取"0"。
    - "0": 表示统计本月。
    - "1": 表示统计上月。
    - "2": 表示统计最近三个月。
    - "3": 表示统计最近六个月。
  --period
    optional    string    query    时间段单位为分钟，与filter参数metric配合使用。
```

## 请求示例

1. 执行 `hcloud FunctionGraph ListStatistics --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud FunctionGraph ListStatistics --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "filter": "value",
    "limit": "value",
    "marker": "value",
    "option": "value",
    "period": "value"
  }
}
```

```bash
hcloud FunctionGraph ListStatistics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count.[N].date
    string    日期
  count.[N].value
    number    使用量
  gbs.[N].date
    string    日期
  gbs.[N].value
    number    使用量
  gpu_gbs.[N].date
    string    日期
  gpu_gbs.[N].value
    number    使用量
  statistics.count.[N].timestamp
    integer    时间戳
  statistics.count.[N].value
    number    值
  statistics.duration.[N].timestamp
    integer    时间戳
  statistics.duration.[N].value
    number    值
  statistics.fail_count.[N].timestamp
    integer    时间戳
  statistics.fail_count.[N].value
    number    值
  statistics.max_duration.[N].timestamp
    integer    时间戳
  statistics.max_duration.[N].value
    number    值
  statistics.min_duration.[N].timestamp
    integer    时间戳
  statistics.min_duration.[N].value
    number    值
  statistics.reject_count.[N].timestamp
    integer    时间戳
  statistics.reject_count.[N].value
    number    值
  statistics.function_error_count.[N].timestamp
    integer    时间戳
  statistics.function_error_count.[N].value
    number    值
  statistics.system_error_count.[N].timestamp
    integer    时间戳
  statistics.system_error_count.[N].value
    number    值
  statistics.reserved_instance_num.[N].timestamp
    integer    时间戳
  statistics.reserved_instance_num.[N].value
    number    值
  statistics.concurrency_num.[N].timestamp
    integer    时间戳
  statistics.concurrency_num.[N].value
    number    值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": [
    {
      "timestamp": 1596679200000,
      "value": -1
    },
    {
      "timestamp": 1596682800000,
      "value": 2
    },
    {
      "timestamp": 1596686400000,
      "value": -1
    }
  ],
  "duration": [
    {
      "timestamp": 1596679200000,
      "value": -1
    },
    {
      "timestamp": 1596682800000,
      "value": 950
    },
    {
      "timestamp": 1596686400000,
      "value": -1
    }
  ],
  "fail_count": [
    {
      "timestamp": 1596679200000,
      "value": -1
    },
    {
      "timestamp": 1596682800000,
      "value": 0
    },
    {
      "timestamp": 1596686400000,
      "value": -1
    }
  ],
  "max_duration": [
    {
      "timestamp": 1596679200000,
      "value": -1
    },
    {
      "timestamp": 1596682800000,
      "value": 740
    },
    {
      "timestamp": 1596686400000,
      "value": -1
    }
  ],
  "min_duration": [
    {
      "timestamp": 1596679200000,
      "value": -1
    },
    {
      "timestamp": 1596682800000,
      "value": 210
    },
    {
      "timestamp": 1596686400000,
      "value": -1
    }
  ],
  "reject_count": [
    {
      "timestamp": 1596679200000,
      "value": -1
    },
    {
      "timestamp": 1596682800000,
      "value": 0
    },
    {
      "timestamp": 1596686400000,
      "value": -1
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
