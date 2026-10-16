# ShowGaussMySqlConfiguration

获取指定参数模板的参数信息。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/configurations/{{configuration_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --configuration_id
    required    string    path    参数模板ID。
```

## 请求示例

```bash
hcloud GaussDB ShowGaussMySqlConfiguration --cli-profile=profileName --project_id=value --configuration_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  configurations.id
    string    参数组ID。
  configurations.name
    string    参数组名称。
  configurations.description
    string    参数组描述。
  configurations.datastore.type
    string    数据库引擎，现在只支持gaussdb-mysql
  configurations.datastore.version
    string    数据库版本。数据库支持的详细版本信息，可调用查询数据库引擎的版本接口获取。
  configurations.created
    string    创建时间，格式为"yyyy-MM-ddTHH:mm:ssZ"。
    
    其中，T指某个时间的开始；Z指时区偏移量。
  configurations.updated
    string    更新时间，格式为"yyyy-MM-ddTHH:mm:ssZ"。
    
    其中，T指某个时间的开始；Z指时区偏移量。
  parameter_values.{*}
    string    参数名和参数值映射关系。用户可以基于默认参数模板的参数，自定义的参数值。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "configurations": {
    "created": "2022-05-15T11:53:34+0000",
    "datastore": {
      "type": "gaussdb-mysql",
      "version": "8.0"
    },
    "description": "parameter1",
    "id": "887ea0d1bb0843c49e8d8e5a09a95652pr07",
    "name": "myparameter",
    "updated": "2022-05-15T11:53:34+0000"
  },
  "parameter_values": {
    "binlog_gtid_simple_recovery": "ON",
    "binlog_rows_query_log_events": "OFF",
    "enforce_gtid_consistency": "ON",
    "gtid_mode": "ON",
    "innodb_online_alter_log_max_size": "134217728",
    "log-bin": "ON",
    "max_user_connections": "10",
    "mount_vip_when_failover": "ON"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
