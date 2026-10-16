# CountOverviews

总览统计信息。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/design/definitions/statistic`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --X-Project-Id
    optional    string    header    项目ID，获取方法请参见[项目ID和账号ID](projectid_accountid.xml)。
    
    多project场景采用AK/SK认证的接口请求，则该字段必选。
```

## 请求示例

```bash
hcloud DataArtsStudio CountOverviews --cli-profile=profileName --project_id=value --workspace=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.value.atomic_index.increase
    integer    本月新增。
  data.value.atomic_index.total
    integer    总量。
  data.value.atomic_index.standard_coverage
    number    标准覆盖率。
  data.value.derivative_index.increase
    integer    本月新增。
  data.value.derivative_index.total
    integer    总量。
  data.value.derivative_index.standard_coverage
    number    标准覆盖率。
  data.value.compound_metric.increase
    integer    本月新增。
  data.value.compound_metric.total
    integer    总量。
  data.value.compound_metric.standard_coverage
    number    标准覆盖率。
  data.value.biz_index.increase
    integer    本月新增。
  data.value.biz_index.total
    integer    总量。
  data.value.biz_index.standard_coverage
    number    标准覆盖率。
  data.value.dimension.increase
    integer    本月新增。
  data.value.dimension.total
    integer    总量。
  data.value.dimension.standard_coverage
    number    标准覆盖率。
  data.value.condition_group.increase
    integer    本月新增。
  data.value.condition_group.total
    integer    总量。
  data.value.condition_group.standard_coverage
    number    标准覆盖率。
  data.value.time_condition.increase
    integer    本月新增。
  data.value.time_condition.total
    integer    总量。
  data.value.time_condition.standard_coverage
    number    标准覆盖率。
  data.value.common_condition.increase
    integer    本月新增。
  data.value.common_condition.total
    integer    总量。
  data.value.common_condition.standard_coverage
    number    标准覆盖率。
  data.value.dimension_logic_table.increase
    integer    本月新增。
  data.value.dimension_logic_table.total
    integer    总量。
  data.value.dimension_logic_table.standard_coverage
    number    标准覆盖率。
  data.value.fact_logic_table.increase
    integer    本月新增。
  data.value.fact_logic_table.total
    integer    总量。
  data.value.fact_logic_table.standard_coverage
    number    标准覆盖率。
  data.value.aggregation_logic_table.increase
    integer    本月新增。
  data.value.aggregation_logic_table.total
    integer    总量。
  data.value.aggregation_logic_table.standard_coverage
    number    标准覆盖率。
  data.value.data_standard.increase
    integer    本月新增。
  data.value.data_standard.total
    integer    总量。
  data.value.data_standard.standard_coverage
    number    标准覆盖率。
  data.value.table_model.increase
    integer    本月新增。
  data.value.table_model.total
    integer    总量。
  data.value.table_model.standard_coverage
    number    标准覆盖率。
  data.value.lookup_table.increase
    integer    本月新增。
  data.value.lookup_table.total
    integer    总量。
  data.value.lookup_table.standard_coverage
    number    标准覆盖率。
  data.value.pending_review
    integer    待我审核。
  data.value.my_applications
    integer    我的申请。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "value": {
      "aggregation_logic_table": {
        "increase": 0,
        "standard_coverage": 0,
        "total": 0
      },
      "atomic_index": {
        "increase": 0,
        "standard_coverage": 0,
        "total": 0
      },
      "biz_index": {
        "increase": 0,
        "standard_coverage": 0,
        "total": 0
      },
      "common_condition": {
        "increase": 0,
        "standard_coverage": 0,
        "total": 0
      },
      "compound_metric": {
        "increase": 0,
        "standard_coverage": 0,
        "total": 0
      },
      "condition_group": {
        "increase": 0,
        "standard_coverage": 0,
        "total": 0
      },
      "data_standard": {
        "increase": 0,
        "standard_coverage": 0,
        "total": 0
      },
      "derivative_index": {
        "increase": 0,
        "standard_coverage": 0,
        "total": 0
      },
      "dimension": {
        "increase": 0,
        "standard_coverage": 0,
        "total": 0
      },
      "dimension_logic_table": {
        "increase": 0,
        "standard_coverage": 0,
        "total": 0
      },
      "fact_logic_table": {
        "increase": 0,
        "standard_coverage": 0,
        "total": 0
      },
      "lookup_table": {
        "increase": 0,
        "standard_coverage": 0,
        "total": 0
      },
      "my_applications": 0,
      "pending_review": 0,
      "table_model": {
        "increase": 0,
        "standard_coverage": 0,
        "total": 0
      },
      "time_condition": {
        "increase": 0,
        "standard_coverage": 0,
        "total": 0
      }
    }
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
