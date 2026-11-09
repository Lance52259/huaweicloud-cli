# ListSqlTemplates

查询SQL模板列表

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/fullsql/query-sql-tpl-list`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --end_at
    required    integer    body    结束时间，Unix timestamp，单位：毫秒
  --instance_id
    required    string    body    实例ID，实例的唯一标识
  --start_at
    required    integer    body    开始时间，Unix timestamp，单位：毫秒
  --asc
    optional    boolean    body    排序顺序，true（正序）、false（逆序）
  --db_name_list.[N]
    optional    array<string>    body    数据库名称列表
  --keyword
    optional    string    body    关键字
  --node_id
    optional    string    body    节点ID，实例节点的唯一标识
  --operation
    optional    string    body    操作类型，可组合，用逗号分隔
  --size
    optional    integer    body    数量，默认30
  --sort
    optional    string    body    排序字段，取值范围：executeNum（执行次数）、totalCost（总耗时）、avgCost（平均耗时）、totalScan（总扫描行数）、avgScan（平均扫描行数）
  --sql_template_id
    optional    string    body    SQL模板ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DAS ListSqlTemplates --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListSqlTemplates --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "asc": true,
    "db_name_list": [
      {}
    ],
    "end_at": 1641081599000,
    "instance_id": "12345",
    "keyword": "SELECT",
    "node_id": "node-123",
    "operation": "SELECT",
    "size": 30,
    "sort": "executeNum",
    "sql_template_id": "12345",
    "start_at": 1640995200000
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DAS ListSqlTemplates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tpl_list.[N].template_id
    string    SQL模板ID
  tpl_list.[N].sql_template
    string    SQL模板
  tpl_list.[N].sql_sample_string
    string    SQL样例
  tpl_list.[N].db_name
    string    数据库名称
  tpl_list.[N].db_names.[N]
    array<string>    数据库列表
  tpl_list.[N].sql_type
    string    SQL类型
  tpl_list.[N].execute_num
    integer    执行次数
  tpl_list.[N].total_cost
    number    总执行耗时 ms
  tpl_list.[N].avg_cost
    number    平均执行耗时 ms
  tpl_list.[N].max_cost
    number    最大执行耗时 ms
  tpl_list.[N].avg_rows_sent
    number    平均返回行数
  tpl_list.[N].max_rows_sent
    number    最大返回行数
  tpl_list.[N].avg_rows_affected
    number    平均影响行数
  tpl_list.[N].max_rows_affected
    number    最大影响行数
  tpl_list.[N].avg_lock_time
    number    平均锁等待时间
  tpl_list.[N].max_lock_time
    number    最大锁等待时间
  tpl_list.[N].total_rows_examined
    number    总扫描行数
  tpl_list.[N].avg_rows_examined
    number    平均扫描行数
  tpl_list.[N].max_rows_examined
    number    最大扫描行数
  tpl_list.[N].tunable
    boolean    是否支持诊断
  tpl_list.[N].total_cost_ratio
    string    执行耗时占比
  tpl_list.[N].total_examined_ratio
    string    扫描行数占比
  tpl_list.[N].execute_num_ratio
    string    执行次数占比
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
