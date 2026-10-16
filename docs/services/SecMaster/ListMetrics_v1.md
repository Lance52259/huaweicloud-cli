# ListMetrics

获取指标列表

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/metrics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    **参数解释：**
    工作空间id。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

```bash
hcloud SecMaster ListMetrics/v1 --cli-profile=profileName --project_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    错误码
  data.[N].name
    string    指标名称
  data.[N].id
    string    指标Id
  data.[N].metric_type
    string    指标类型， 当前仅支持创建日志类型指标
  data.[N].data_type
    string    数据类型, 当前仅支持创建统计指标
  data.[N].metric_dimension
    integer    指标结果维度，0维：单个数字，2维：图表或表格，3+维：多标签图表, metric_type为DERIVED必填，其他类型选填（COMPOUND时必为0）
  data.[N].cache_ttl
    integer    缓存生命周期，单位s
  data.[N].report_period
    integer    上报周期，埋点指标时必填，单位s
  data.[N].is_built_in
    boolean    是否为系统指标
  data.[N].effective_column
    string    生效的列, 当有该参数时，使用指定列作为指标数据结果
  data.[N].max_query_range
    integer    指标支持的最大检索范围，单位：天；复合指标时，数值为derived_metrics列表元素中最小值
  data.[N].derived_metrics.[N].metric_dimension
    integer    衍生指标结果维度，0维：单个数字，2维：图表或表格，3+维：多标签图表
  data.[N].derived_metrics.[N].max_query_range
    integer    指标支持的最大检索范围，单位：天；
  data.[N].derived_metrics.[N].date_start
    string    指标查询范围相对起始时间 datemath表达式
  data.[N].derived_metrics.[N].date_end
    string    指标查询范围相对截止时间 datemath表达式
  data.[N].derived_metrics.[N].date_format
    string    时间格式，epoch_millis;epoch_second;yyyy-MM-dd'T'HH:mm:ss.SSSZ
  data.[N].derived_metrics.[N].query_type
    string    获取指标结果方式，cbsl, api, dsl, sql
  data.[N].derived_metrics.[N].query_function
    string    -
  data.[N].compound_expression
    string    metric_type为DERIVED时填写, 复合指标的表达式
  data.[N].metric_format.[N].data
    string    数据格式
  data.[N].metric_format.[N].display
    string    显示格式
  data.[N].metric_format.[N].display_param.{*}
    string    显示参数
  data.[N].metric_format.[N].data_param.{*}
    string    数据参数
  data.[N].metric_expand_dim.labels.[N]
    array<string>    维度扩充标签
  data.[N].metric_expand_dim.functions.[N]
    array<string>    维度扩充方法，填写指标数据面内置方法， 参数index从1开始
  data.[N].version
    string    安全云脑版本
  message
    string    响应信息
  offset
    integer    分页
  request_id
    string    请求ID
  limit
    integer    每页个数
  success
    boolean    是否响应成功
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
  "data": [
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
  ],
  "message": "Error message",
  "success": true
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
