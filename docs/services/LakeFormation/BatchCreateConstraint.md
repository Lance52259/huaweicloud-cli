# BatchCreateConstraint

批量创建表的列限制条件

- 云服务：LakeFormation（LakeFormation）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/instances/{{instance_id}}/catalogs/{{catalog_name}}/databases/{{database_name}}/tables/{{table_name}}/constraints`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --catalog_name
    required    string    path    catalog名字
  --database_name
    required    string    path    数据库名字
  --instance_id
    required    string    path    实例ID
  --table_name
    required    string    path    表名称
  --check_constraints.[N].check_expression
    optional    string    body    检查条件表达式
  --check_constraints.[N].column_name
    optional    string    body    列名
  --check_constraints.[N].constraint_name
    optional    string    body    constraint Name
  --check_constraints.[N].enable_constraint
    optional    boolean    body    enable constraint
  --check_constraints.[N].rely_constraint
    optional    boolean    body    constraint is rely when Query
  --check_constraints.[N].validate_constraint
    optional    boolean    body    constraint is validated
  --constraint_type
    optional    string    body    限制类型
  --default_constraints.[N].column_name
    optional    string    body    列名
  --default_constraints.[N].constraint_name
    optional    string    body    constraint Name
  --default_constraints.[N].default_value
    optional    string    body    默认值
  --default_constraints.[N].enable_constraint
    optional    boolean    body    enable constraint
  --default_constraints.[N].rely_constraint
    optional    boolean    body    constraint is rely when Query
  --default_constraints.[N].validate_constraint
    optional    boolean    body    constraint is validated
  --foreign_keys.[N].delete_rule
    optional    integer    body    当被引用表中被引用的记录被删除，本表中对应记录的删除规则
  --foreign_keys.[N].enable_constraint
    optional    boolean    body    外键是否启用
  --foreign_keys.[N].foreign_key_column_name
    optional    string    body    引用列名
  --foreign_keys.[N].foreign_key_name
    optional    string    body    外键名称
  --foreign_keys.[N].key_sequence
    optional    integer    body    外键排列规则
  --foreign_keys.[N].parent_key_column_name
    optional    string    body    被引用列名
  --foreign_keys.[N].parent_key_database_name
    optional    string    body    被引用表的数据库名
  --foreign_keys.[N].parent_key_name
    optional    string    body    被引用键名称
  --foreign_keys.[N].parent_key_table_name
    optional    string    body    被引用表的表名
  --foreign_keys.[N].rely_constraint
    optional    boolean    body    is foreign Key rely
  --foreign_keys.[N].update_rule
    optional    integer    body    当被引用表中被引用的记录被修改，本表中对应记录的更新规则
  --foreign_keys.[N].validate_constraint
    optional    boolean    body    外键是否可用
  --not_null_constraints.[N].column_name
    optional    string    body    列名
  --not_null_constraints.[N].constraint_name
    optional    string    body    constraint Name
  --not_null_constraints.[N].enable_constraint
    optional    boolean    body    enable constraint
  --not_null_constraints.[N].rely_constraint
    optional    boolean    body    constraint is rely when Query
  --not_null_constraints.[N].validate_constraint
    optional    boolean    body    constraint is validated
  --primary_keys.[N].column_name
    optional    string    body    列名称
  --primary_keys.[N].enable_constraint
    optional    boolean    body    是否启用主键
  --primary_keys.[N].key_sequence
    optional    integer    body    主键排序顺序
  --primary_keys.[N].primary_key_name
    optional    string    body    主键名称
  --primary_keys.[N].rely_constraint
    optional    boolean    body    是否被外键依赖
  --primary_keys.[N].validate_constraint
    optional    boolean    body    限制条件是否可用
  --unique_constraints.[N].column_name
    optional    string    body    列名
  --unique_constraints.[N].constraint_name
    optional    string    body    constraint Name
  --unique_constraints.[N].enable_constraint
    optional    boolean    body    enable constraint
  --unique_constraints.[N].key_sequence
    optional    integer    body    列序号（限制条件中第几位）
  --unique_constraints.[N].rely_constraint
    optional    boolean    body    constraint is rely when Query
  --unique_constraints.[N].validate_constraint
    optional    boolean    body    constraint is validated
```

## 请求示例

1. 执行 `hcloud LakeFormation BatchCreateConstraint --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LakeFormation BatchCreateConstraint --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "check_constraints": [
      {
        "check_expression": "value",
        "column_name": "value",
        "constraint_name": "value",
        "enable_constraint": true,
        "rely_constraint": true,
        "validate_constraint": true
      }
    ],
    "constraint_type": "value",
    "default_constraints": [
      {
        "column_name": "value",
        "constraint_name": "value",
        "default_value": "value",
        "enable_constraint": true,
        "rely_constraint": true,
        "validate_constraint": true
      }
    ],
    "foreign_keys": [
      {
        "delete_rule": 1,
        "enable_constraint": true,
        "foreign_key_column_name": "value",
        "foreign_key_name": "value",
        "key_sequence": 1,
        "parent_key_column_name": "value",
        "parent_key_database_name": "value",
        "parent_key_name": "value",
        "parent_key_table_name": "value",
        "rely_constraint": true,
        "update_rule": 1,
        "validate_constraint": true
      }
    ],
    "not_null_constraints": [
      {
        "column_name": "value",
        "constraint_name": "value",
        "enable_constraint": true,
        "rely_constraint": true,
        "validate_constraint": true
      }
    ],
    "primary_keys": [
      {
        "column_name": "value",
        "enable_constraint": true,
        "key_sequence": 1,
        "primary_key_name": "value",
        "rely_constraint": true,
        "validate_constraint": true
      }
    ],
    "unique_constraints": [
      {
        "column_name": "value",
        "constraint_name": "value",
        "enable_constraint": true,
        "key_sequence": 1,
        "rely_constraint": true,
        "validate_constraint": true
      }
    ]
  },
  "path": {
    "catalog_name": "value",
    "database_name": "value",
    "instance_id": "value",
    "project_id": "value",
    "table_name": "value"
  }
}
```

```bash
hcloud LakeFormation BatchCreateConstraint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "common.01000001",
  "error_msg": "failed to read http request, please check your input, code: 400, reason: Type mismatch., cause: TypeMismatchException"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error": {
    "code": "403",
    "message": "X-Auth-Token is invalid in the request",
    "title": "Forbidden"
  },
  "error_code": "403",
  "error_msg": "X-Auth-Token is invalid in the request",
  "title": "Forbidden"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "common.01000001",
  "error_msg": "response status exception, code: 404"
}
```
### 错误响应示例（HTTP 408）

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "common.00000500",
  "error_msg": "internal error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
