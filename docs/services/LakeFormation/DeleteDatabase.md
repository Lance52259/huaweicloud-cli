# DeleteDatabase

删除指定数据库，catalog的默认数据库不允许删除。
cascade: 指定为true时，删除数据库下的表；指定为false时，只能删除空的数据库。
delete_data: 指定为true时，级联删除会将表的数据放入回收站；指定为false时，不删除表数据。
删除数据库后不支持恢复数据库下的事务表。

- 云服务：LakeFormation（LakeFormation）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/instances/{{instance_id}}/catalogs/{{catalog_name}}/databases/{{database_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --catalog_name
    required    string    path    catalog名称。只能包含字母、数字和下划线,且长度为1~256个字符。
  --database_name
    required    string    path    数据库名称。只能包含中文、字母、数字、下划线、中划线,且长度为1~128个字符。
  --instance_id
    required    string    path    LakeFormation实例ID。创建实例时自动生成。例如:2180518f-42b8-4947-b20b-adfc53981a25。
  --cascade
    optional    boolean    query    是否级联删除数据库下的表、分区以及函数。默认为false。
  --delete_data
    optional    boolean    query    是否删除数据库路径下的数据,该参数只针对内表生效,外表不会删除数据。默认为false。
  --is_async
    optional    boolean    query    是否异步删除,默认为false。
```

## 请求示例

1. 执行 `hcloud LakeFormation DeleteDatabase --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LakeFormation DeleteDatabase --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "catalog_name": "value",
    "database_name": "value",
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "cascade": true,
    "delete_data": true,
    "is_async": true
  }
}
```

```bash
hcloud LakeFormation DeleteDatabase --cli-profile=profileName --cli-jsonInput=request.json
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
