# UpdateMetrics

更新指标定义

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/metrics/{{metric_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --metric_id
    required    string    path    指标ID
  --workspace_id
    required    string    path    **参数解释：**
    工作空间id。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --cache_ttl
    required    integer    body    缓存生命周期，单位s
  --data_type
    required    string    body    数据类型, 当前仅支持创建统计指标
  --metric_type
    required    string    body    指标类型， 当前仅支持创建日志类型指标
  --name
    required    string    body    指标名称
  --compound_expression
    optional    string    body    metric_type为DERIVED时填写, 复合指标的表达式
  --derived_metrics.[N].date_end
    optional    string    body    指标查询范围相对截止时间 datemath表达式
  --derived_metrics.[N].date_format
    optional    string    body    时间格式，epoch_millis;epoch_second;yyyy-MM-dd'T'HH:mm:ss.SSSZ
  --derived_metrics.[N].date_start
    optional    string    body    指标查询范围相对起始时间 datemath表达式
  --derived_metrics.[N].max_query_range
    optional    integer    body    指标支持的最大检索范围，单位：天；
  --derived_metrics.[N].metric_dimension
    optional    integer    body    衍生指标结果维度，0维：单个数字，2维：图表或表格，3+维：多标签图表
  --derived_metrics.[N].query_function
    optional    string    body    -
  --derived_metrics.[N].query_type
    optional    string    body    获取指标结果方式，cbsl, api, dsl, sql
  --effective_column
    optional    string    body    生效的列, 当有该参数时，使用指定列作为指标数据结果
  --id
    optional    string    body    指标Id
  --is_built_in
    optional    boolean    body    是否为系统指标
  --max_query_range
    optional    integer    body    指标支持的最大检索范围，单位：天；复合指标时，数值为derived_metrics列表元素中最小值
  --metric_dimension
    optional    integer    body    指标结果维度，0维：单个数字，2维：图表或表格，3+维：多标签图表, metric_type为DERIVED必填，其他类型选填（COMPOUND时必为0）
  --metric_expand_dim.functions.[N]
    optional    array<string>    body    维度扩充方法，填写指标数据面内置方法， 参数index从1开始
  --metric_expand_dim.labels.[N]
    optional    array<string>    body    维度扩充标签
  --metric_format.[N].data
    optional    string    body    数据格式
  --metric_format.[N].data_param.{*}
    optional    string    body    数据参数
  --metric_format.[N].display
    optional    string    body    显示格式
  --metric_format.[N].display_param.{*}
    optional    string    body    显示参数
  --report_period
    optional    integer    body    上报周期，埋点指标时必填，单位s
  --version
    optional    string    body    安全云脑版本
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster UpdateMetrics/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster UpdateMetrics/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cache_ttl": 10,
    "compound_expression": "($1+$3)/$2",
    "data_type": "STATISTICS",
    "derived_metrics": [
      {
        "date_end": "now-5d",
        "date_format": "yyyy-MM-dd'T'HH:mm:ss.SSSZ",
        "date_start": "now-7d",
        "max_query_range": 5,
        "metric_dimension": 0,
        "query_function": "{\"dataspace_id\":\"3939573a-12a0-436f-b0e5-ab2872a1fde9\",\"pipe_id\":\"9db9d8a6-d9e6-4b32-990e-40f0afe4655d\",\"query\":\"* | select ack_pps, device_type as type\",\"sort\":\"desc\",\"from\":1663203171317,\"to\":1663204071317}",
        "query_type": "cbsl"
      }
    ],
    "effective_column": "0:2",
    "id": "aaba0b018234425a80001db96b82568a",
    "is_built_in": true,
    "max_query_range": 5,
    "metric_dimension": 0,
    "metric_expand_dim": {
      "functions": [
        {}
      ],
      "labels": [
        {}
      ]
    },
    "metric_format": [
      {
        "data": "string",
        "data_param": {
          "{*}": "value"
        },
        "display": "string",
        "display_param": {
          "{*}": "value"
        }
      }
    ],
    "metric_type": "LOGGING",
    "name": "TOP5",
    "report_period": 0,
    "version": "23.9.0"
  },
  "path": {
    "metric_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster UpdateMetrics/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    指标名称
  id
    string    指标Id
  metric_type
    string    指标类型， 当前仅支持创建日志类型指标
  data_type
    string    数据类型, 当前仅支持创建统计指标
  metric_dimension
    integer    指标结果维度，0维：单个数字，2维：图表或表格，3+维：多标签图表, metric_type为DERIVED必填，其他类型选填（COMPOUND时必为0）
  cache_ttl
    integer    缓存生命周期，单位s
  report_period
    integer    上报周期，埋点指标时必填，单位s
  is_built_in
    boolean    是否为系统指标
  effective_column
    string    生效的列, 当有该参数时，使用指定列作为指标数据结果
  max_query_range
    integer    指标支持的最大检索范围，单位：天；复合指标时，数值为derived_metrics列表元素中最小值
  derived_metrics.[N].metric_dimension
    integer    衍生指标结果维度，0维：单个数字，2维：图表或表格，3+维：多标签图表
  derived_metrics.[N].max_query_range
    integer    指标支持的最大检索范围，单位：天；
  derived_metrics.[N].date_start
    string    指标查询范围相对起始时间 datemath表达式
  derived_metrics.[N].date_end
    string    指标查询范围相对截止时间 datemath表达式
  derived_metrics.[N].date_format
    string    时间格式，epoch_millis;epoch_second;yyyy-MM-dd'T'HH:mm:ss.SSSZ
  derived_metrics.[N].query_type
    string    获取指标结果方式，cbsl, api, dsl, sql
  derived_metrics.[N].query_function
    string    -
  compound_expression
    string    metric_type为DERIVED时填写, 复合指标的表达式
  metric_format.[N].data
    string    数据格式
  metric_format.[N].display
    string    显示格式
  metric_format.[N].display_param.{*}
    string    显示参数
  metric_format.[N].data_param.{*}
    string    数据参数
  metric_expand_dim.labels.[N]
    array<string>    维度扩充标签
  metric_expand_dim.functions.[N]
    array<string>    维度扩充方法，填写指标数据面内置方法， 参数index从1开始
  version
    string    安全云脑版本
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cache_ttl": 10,
  "data_type": "STATISTICS",
  "derived_metrics": [],
  "id": "b1f1e000-59d0-4030-bfb7-c4bff9c5ddb4",
  "is_built_in": false,
  "max_query_range": 5,
  "metric_dimension": 0,
  "metric_format": [],
  "metric_type": "LOGGING",
  "name": "name",
  "report_period": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
