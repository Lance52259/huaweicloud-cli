# ListSecurityDatasourceActions

查询数据操作信息

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/security/permission-sets/datasource/actions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --cluster_id
    required    string    query    集群ID，获取方法请参见[查询单个数据连接信息](ShowDataconnection.xml)
    * 查询Hive和DWS数据源操作信息时该数值为必填项，当数据源为DLI时无需填写
  --datasource_type
    required    string    query    数据源类型
    * HIVE数据源
    * DWS数据源
    * DLI数据源
  --parent_permission_set_id
    required    string    query    父权限集ID。获取方法请参见[查询权限集列表](ListSecurityPermissionSets.xml)
    注意：
    * 当该值为0时，则所有库表均支持查询
    * 当该值为父权限集ID时，则基于父权限集中的权限查询
  --column_name
    optional    string    query    数据字段名称
  --database_name
    optional    string    query    数据库名
    `注意：该值作为查询关键字时，不能与url同时存在，需要指定其一进行查询`
  --schema_name
    optional    string    query    schema名称
  --table_name
    optional    string    query    数据表名称
  --url
    optional    string    query    url路径名称
    `注意：该值作为查询关键字时，不能与database_name同时存在，需要指定其一进行查询`
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListSecurityDatasourceActions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListSecurityDatasourceActions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_id": "value",
    "column_name": "value",
    "database_name": "value",
    "datasource_type": "value",
    "parent_permission_set_id": "value",
    "schema_name": "value",
    "table_name": "value",
    "url": "value"
  }
}
```

```bash
hcloud DataArtsStudio ListSecurityDatasourceActions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  permission_actions.[N]
    array<string>    HIVE数据源支持权限操作类型：
      * `ALL` - 所有执行权限
      * `SELECT` - 查询权限
      * `UPDATE` - 更新权限
      * `CREATE` - 创建权限
      * `DROP` - drop操作权限
      * `ALTER` - alter操作权限
      * `INDEX` - 索引操作权限
      * `READ` - 可读权限
      * `WRITE` - 可写权限
    
    DLI数据源支持权限操作类型：
      * `SELECT` - 查询权限
      * `DROP` - drop操作权限
      * `ALTER` - alter操作权限
      * `INSERT` - 插入数据权限
      * `CREATE_TABLE` - 创建表权限
    
    DWS数据源支持权限操作类型：
      * `ALL` - 所有执行权限
      * `SELECT` - 查询权限
      * `UPDATE` - 更新权限
      * `DROP` - drop操作权限
      * `ALTER` - alter操作权限
      * `INSERT` - 插入数据权限
      * `CREATE_TABLE` - 创建表权限
      * `DELETE` - 删除数据权限
      * `CREATE_SCHEMA` - 创建schema权限
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "permission_actions": [
    "ALL",
    "SELECT",
    "UPDATE",
    "CREATE",
    "DROP",
    "ALTER",
    "INDEX",
    "READ",
    "WRITE"
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
