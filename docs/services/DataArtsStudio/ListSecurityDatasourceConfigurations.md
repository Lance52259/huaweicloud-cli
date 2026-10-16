# ListSecurityDatasourceConfigurations

查询数据源可配置权限

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/security/permission-sets/datasource/configurations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
```

## 请求示例

```bash
hcloud DataArtsStudio ListSecurityDatasourceConfigurations --cli-profile=profileName --project_id=value --workspace=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  configurations.[N].datasource_type
    string    数据源类型
  configurations.[N].permission_types.[N]
    array<string>    权限类型：
      * `ALLOW` - 设置数据源操作权限类型为允许对资源访问
  configurations.[N].permission_actions.[N]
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
  "configurations": [
    {
      "datasource_type": "HIVE",
      "permission_actions": [
        "ALL",
        "SELECT",
        "UPDATE"
      ],
      "permission_types": [
        "ALLOW"
      ]
    }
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
