# ShowConfiguration

获取指定参数模板的参数。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/configurations/{{config_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --config_id
    required    string    path    参数模板ID。
```

## 请求示例

```bash
hcloud RDS ShowConfiguration --cli-profile=profileName --project_id=value --config_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "configuration_parameters": [
    {
      "description": "auto_increment_increment and auto_increment_offset are intended for use with master-to-master replication, and can be used to control the operation of AUTO_INCREMENT columns.",
      "name": "auto_increment_increment",
      "readonly": true,
      "restart_required": false,
      "type": "integer",
      "value": "1",
      "value_range": "1-65535"
    },
    {
      "description": "The autocommit mode. If set to ON, all changes to a table take effect immediately. If set to OFF, you must use COMMIT to accept a transaction or ROLLBACK to cancel it.",
      "name": "autocommit",
      "readonly": true,
      "restart_required": false,
      "type": "boolean",
      "value": "ON",
      "value_range": "ON|OFF"
    }
  ],
  "created": "2017-05-05T04:40:51+0800",
  "datastore_name": "mysql",
  "datastore_version_name": "5.6",
  "description": "Default parameter template for mysql 5.6",
  "id": "07fc12a8e0e94df7a3fcf53d0b5e1605pr01",
  "name": "default-mysql-5.6",
  "updated": "2017-05-05T04:40:51+0800"
}
```
### 错误响应示例（HTTP default）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例名称已存在。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
