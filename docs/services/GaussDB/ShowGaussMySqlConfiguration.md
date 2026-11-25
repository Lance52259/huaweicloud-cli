# ShowGaussMySqlConfiguration

获取指定参数模板的参数信息。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/configurations/{{configuration_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

## 响应结构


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
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
