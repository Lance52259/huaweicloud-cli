# ListTableMeta

通过数据库通配符和表通配符，找到符合条件的表并返回表的描述信息。

- 云服务：LakeFormation（LakeFormation）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/instances/{{instance_id}}/catalogs/{{catalog_name}}/databases/tables`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --catalog_name
    required    string    path    catalog名字
  --instance_id
    required    string    path    实例Id
  --database_name_pattern
    optional    string    query    数据库通配符
  --limit
    optional    integer    query    返回的条目数量
  --marker
    optional    string    query    查询的起始记录ID
  --reverse_page
    optional    boolean    query    是否查询上一页
  --table_name_pattern
    optional    string    query    表名通配符
  --table_types
    optional    array<string>    query    查询的表类型
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud LakeFormation ListTableMeta --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LakeFormation ListTableMeta --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "catalog_name": "value",
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "database_name_pattern": "value",
    "limit": 1,
    "marker": "value",
    "reverse_page": true,
    "table_name_pattern": "value",
    "table_types": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud LakeFormation ListTableMeta --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  table_metas.[N].catalog_name
    string    表名
  table_metas.[N].database_name
    string    数据库名字
  table_metas.[N].table_name
    string    表名字
  table_metas.[N].table_type
    string    表类型
  table_metas.[N].comments
    string    表描述信息
  table_metas.[N].table_format
    string    **参数解释:**
    表格式。支持{HIVE,ICEBERG,LANCE,PAIMON}，默认值为HIVE
    **约束限制:**
    可选值为：HIVE, ICEBERG, LANCE,PAIMON
  table_metas.[N].columns.[N].column_type
    string    列类型，包括array bigint binary boolean char date decimal double float int interval map set smallint string struct timestamp tinyint union varchar
  table_metas.[N].columns.[N].column_name
    string    列名
  table_metas.[N].columns.[N].comment
    string    列描述信息
  table_metas.[N].columns.[N].advance_column_type
    string    用户自定义类型名称，当且仅当column_type为struct，字段可填写。该字段存在值时，表示用户自定义的高阶类型
  table_metas.[N].partition_keys.[N].column_type
    string    列类型，包括array bigint binary boolean char date decimal double float int interval map set smallint string struct timestamp tinyint union varchar
  table_metas.[N].partition_keys.[N].column_name
    string    列名
  table_metas.[N].partition_keys.[N].comment
    string    列描述信息
  table_metas.[N].partition_keys.[N].advance_column_type
    string    用户自定义类型名称，当且仅当column_type为struct，字段可填写。该字段存在值时，表示用户自定义的高阶类型
  table_metas.[N].external_table_id
    string    用户端表id，创建时指定，不可修改。
  page_info.current_count
    integer    本次返回的对象个数
  page_info.next_marker
    string    下一页查询地址
  page_info.previous_marker
    string    上一页查询地址
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 2
  },
  "table_metas": [
    {
      "catalog_name": "hive",
      "comments": "",
      "database_name": "default",
      "table_name": "tbla",
      "table_type": "MANAGED_TABLE"
    },
    {
      "catalog_name": "hive",
      "comments": "",
      "database_name": "default",
      "table_name": "tblb",
      "table_type": "MANAGED_TABLE"
    }
  ]
}
```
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
