# ShowExecuteResultWithoutKeyNoRetry

查询SQL执行结果（POST）

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/connections/{{connection_id}}/get-execute-result-without-key`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connection_id
    required    string    path    连接ID
  --execute_id
    required    string    body    SQL执行ID
```

## 请求示例

```bash
hcloud DAS ShowExecuteResultWithoutKeyNoRetry --cli-profile=profileName --project_id=value --connection_id=value --execute_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  column_values.[N]
    array<object>    字段值
  metadata.[N].auto_increment
    boolean    是否自增
  metadata.[N].data_type
    string    数据类型
  metadata.[N].db_name
    string    数据库名称
  metadata.[N].label
    string    标签
  metadata.[N].name
    string    名称
  metadata.[N].real_name
    string    实际名称
  metadata.[N].size
    integer    尺寸大小
  metadata.[N].table_name
    string    表名
  metadata.[N].schema_name
    string    schema名称
  metadata.[N].readonly
    boolean    是否只读
  metadata.[N].is_binary
    boolean    是否二进制
  metadata.[N].int_data_type
    integer    数据类型
  result_type
    string    结果集类型
  rows
    integer    行数
  time_delay
    integer    执行耗时
  can_edit
    boolean    结果集是否可编辑
  can_export
    boolean    结果集是否可导出
  edit_db_name
    string    编辑库名
  edit_table
    string    编辑表名
  edit_primary_keys.[N]
    array<string>    主键信息
  cannot_edit_reason
    integer    不能编辑的原因
  extend_datas.[N]
    array<object>    额外信息
  data_sum
    integer    数据总量
  big_table
    boolean    是否为大表
  warning.[N]
    array<string>    执行命令告警信息
  sql
    string    要执行的SQL语句
  explain_sql
    boolean    是否为执行计划语句
  page_state
    string    页面状态
  exceed_data
    boolean    查询结果是否超过规定大小
  execute_status
    string    执行状态（finished：执行完毕，pending：执行中）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
