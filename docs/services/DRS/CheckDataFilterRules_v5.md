# CheckDataFilterRules

校验数据过滤规则

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/jobs/{{job_id}}/check-filter-rules`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --job_id
    required    string    path    DRS任务的唯一标识。用于指定需要校验数据过滤规则的具体同步任务。可通过查询任务列表接口获取已有任务的job_id。
  --advanced_setting_list.[N].col_names
    optional    string    body    列名
  --advanced_setting_list.[N].db_name
    optional    string    body    库名
  --advanced_setting_list.[N].indexes
    optional    string    body    优化查询所需的索引
  --advanced_setting_list.[N].prim_key_or_indexes
    optional    string    body    主键或唯一索引
  --advanced_setting_list.[N].table_name
    optional    string    body    表名
  --advanced_setting_list.[N].values
    optional    string    body    过滤条件
  --data_filter_type
    optional    string    body    数据过滤类型。用于指定数据过滤规则的模式，common表示简单条件过滤（单表过滤条件），config表示关联表过滤（多表关联条件过滤）。 取值：common（简单条件过滤）/config（关联表过滤）。 约束：当简单条件过滤是子查询时，需要先校验关联条件，关联条件校验成功之后，需要保存关联条件。
  --general_filtering_list.[N].filter_object_list.[N].id
    optional    string    body    数据过滤对象的唯一标识。用于标识待过滤的数据库对象，填写格式为层级路径形式。 约束：填写格式为以下三种之一：库名-*-*-表名、schema名-*-*-表名、库名-*-*-schema名-*-*-表名。
  --general_filtering_list.[N].filter_object_list.[N].object_alias_name
    optional    string    body    数据过滤对象映射名称
  --general_filtering_list.[N].filter_object_list.[N].object_name
    optional    string    body    数据过滤对象的名称。即当前需要进行过滤操作的具体数据库表名。
  --general_filtering_list.[N].filter_object_list.[N].object_type
    optional    string    body    数据过滤对象的类型。标识当前过滤对象的数据库对象类型，如表、视图、存储过程等。
  --general_filtering_list.[N].filter_object_list.[N].parent_id
    optional    string    body    数据过滤对象的父级对象标识。用于标识当前过滤对象所属的上级数据库对象（库或Schema）。 约束：填写格式为以下三种之一：库名、schema名、库名-*-*-schema名。
  --general_filtering_list.[N].source_filter_condition
    optional    string    body    源端数据库的过滤条件SQL语句。用于定义源库数据过滤规则，支持SQL子查询等高级过滤表达式。当数据过滤涉及子查询场景时，需要通过此字段配置查询条件。
  --source
    optional    string    body    校验请求的来源场景。用于区分数据过滤规则校验是来自数据同步任务执行场景，还是来自数据对比任务执行场景。 取值：job（数据同步任务执行时的过滤规则校验）/compare（数据对比任务执行时的过滤规则校验）
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DRS CheckDataFilterRules/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS CheckDataFilterRules/v5 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "advanced_setting_list": [
      {
        "col_names": "string",
        "db_name": "string",
        "indexes": "id或者id,name",
        "prim_key_or_indexes": "id或者id,name",
        "table_name": "string",
        "values": "id \u003e 1"
      }
    ],
    "data_filter_type": "common,config",
    "general_filtering_list": [
      {
        "filter_object_list": [
          {
            "id": "test_drs-*-*-mysql3",
            "object_alias_name": "string",
            "object_name": "mysql3",
            "object_type": "table",
            "parent_id": "test_drs"
          }
        ],
        "source_filter_condition": "id in (select id from test_drs.mysql5 where id \u003e 1)"
      }
    ],
    "source": "job"
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DRS CheckDataFilterRules/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  id
    string    异步校验任务的查询标识。提交数据过滤规则校验请求后返回的任务ID，用于后续通过查询/v5/{project_id}/job/{job_id}/data-filtering/result接口获取校验结果。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "id": "0eacda0b-9422-4535-8b62-537d1833638b"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10000010",
  "error_msg": "Job does not exist, please check job ID."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
