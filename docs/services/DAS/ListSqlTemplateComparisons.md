# ListSqlTemplateComparisons

查询SQL模板对比列表

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/fullsql/query-sql-tpl-cmp-list`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --end_at1
    required    integer    body    对比日期1结束时间，单位毫秒
  --end_at2
    required    integer    body    对比日期2结束时间，单位毫秒
  --instance_id
    required    string    body    实例ID，实例的唯一标识
  --start_at1
    required    integer    body    对比日期1开始时间，单位毫秒
  --start_at2
    required    integer    body    对比日期2开始时间，单位毫秒
  --asc
    optional    boolean    body    排序顺序，true（正序）、false（倒序）
  --compare_type
    optional    string    body    对比类型，time 时间段对比，node 节点对比，默认time
  --db_name_list.[N]
    optional    array<string>    body    数据库名称列表
  --keyword
    optional    string    body    关键字，模糊搜索
  --node_id
    optional    string    body    节点ID，实例节点的唯一标识
  --node_id1
    optional    string    body    节点对比方1 ID， node模式必选
  --node_id2
    optional    string    body    节点对比方2 ID， node模式必选
  --operation
    optional    string    body    操作类型，可组合，用逗号分隔
  --size
    optional    integer    body    单次查询数量
  --sort
    optional    string    body    排序字段，取值范围：executeNum（执行次数）、totalCost（总耗时）、avgCost（平均耗时）、totalScan（总扫描行数）、avgScan（平均扫描行数）
  --sql_template_id
    optional    string    body    SQL模板ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DAS ListSqlTemplateComparisons --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListSqlTemplateComparisons --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "asc": true,
    "compare_type": "time",
    "db_name_list": [
      {}
    ],
    "end_at1": 1641081599000,
    "end_at2": 1641167999000,
    "instance_id": "12345",
    "keyword": "SELECT",
    "node_id": "node-123",
    "node_id1": "node-123",
    "node_id2": "node-456",
    "operation": "SELECT",
    "size": 30,
    "sort": "executeNum",
    "sql_template_id": "12345",
    "start_at1": 1640995200000,
    "start_at2": 1641081600000
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DAS ListSqlTemplateComparisons --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto1.template_id
    string    SQL模板ID
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto1.sql_template
    string    SQL模板
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto1.sql_sample_string
    string    SQL样例
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto1.db_names.[N]
    array<string>    数据库列表
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto1.db_name
    string    数据库名称
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto1.sql_type
    string    SQL类型
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto1.execute_num
    integer    执行次数
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto1.total_cost
    number    总执行耗时 ms
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto1.avg_cost
    number    平均执行耗时 ms
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto1.max_cost
    number    最大执行耗时 ms
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto1.avg_rows_sent
    number    平均返回行数
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto1.max_rows_sent
    number    最大返回行数
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto1.avg_rows_affected
    number    平均影响行数
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto1.max_rows_affected
    number    最大影响行数
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto1.avg_lock_time
    number    平均锁等待时间
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto1.max_lock_time
    number    最大锁等待时间
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto1.total_rows_examined
    number    总扫描行数
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto1.avg_rows_examined
    number    平均扫描行数
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto1.max_rows_examined
    number    最大扫描行数
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto1.total_cost_ratio
    string    执行耗时占比
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto1.total_examined_ratio
    string    扫描行数占比
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto1.execute_num_ratio
    string    执行次数占比
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto2.template_id
    string    SQL模板ID
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto2.sql_template
    string    SQL模板
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto2.sql_sample_string
    string    SQL样例
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto2.db_names.[N]
    array<string>    数据库列表
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto2.db_name
    string    数据库名称
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto2.sql_type
    string    SQL类型
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto2.execute_num
    integer    执行次数
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto2.total_cost
    number    总执行耗时 ms
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto2.avg_cost
    number    平均执行耗时 ms
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto2.max_cost
    number    最大执行耗时 ms
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto2.avg_rows_sent
    number    平均返回行数
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto2.max_rows_sent
    number    最大返回行数
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto2.avg_rows_affected
    number    平均影响行数
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto2.max_rows_affected
    number    最大影响行数
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto2.avg_lock_time
    number    平均锁等待时间
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto2.max_lock_time
    number    最大锁等待时间
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto2.total_rows_examined
    number    总扫描行数
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto2.avg_rows_examined
    number    平均扫描行数
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto2.max_rows_examined
    number    最大扫描行数
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto2.total_cost_ratio
    string    执行耗时占比
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto2.total_examined_ratio
    string    扫描行数占比
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto2.execute_num_ratio
    string    执行次数占比
  sql_tpl_cmp_dto_list.[N].new
    boolean    是否为新增数据
  sql_tpl_cmp_dto_list.[N].execute_time_increase
    boolean    是否有执行时间增长
  sql_tpl_cmp_dto_list.[N].lock_wait_increase
    boolean    是否有锁等待时间增长
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
