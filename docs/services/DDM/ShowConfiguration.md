# ShowConfiguration

获取指定参数模板的参数

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/configurations/{{config_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --config_id
    required    string    path    参数模板ID。
```

## 请求示例

```bash
hcloud DDM ShowConfiguration --cli-profile=profileName --project_id=value --config_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    参数组ID。
  name
    string    参数组名称。
  datastore_name
    string    数据库名称。
  description
    string    描述。
  created
    string    创建时间，格式为"yyyy-MM-ddTHH:mm:ssZ"。
    其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
  updated
    string    更新时间，格式为"yyyy-MM-ddTHH:mm:ssZ"。
    其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
  configuration_parameters.[N].name
    string    参数名称。
  configuration_parameters.[N].value
    string    参数值。
  configuration_parameters.[N].restart_required
    boolean    是否需要重启。
    
    “false”表示否。
    “true”表示是。
  configuration_parameters.[N].readonly
    boolean    是否只读。
    
    “false”表示否。
    “true”表示是。
  configuration_parameters.[N].value_range
    string    参数值范围，如integer取值0-1、boolean取值true或者false等。
  configuration_parameters.[N].type
    string    参数类型，取值为“string”、“integer”、“boolean”、“list”或“float”之一。
  configuration_parameters.[N].description
    string    参数描述。
```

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
      "description": "The autocommit mode. If set to ON, all changes to a table take effect immediately. If set to OFF, you must use COMMIT to accept a transaction or ROLLBACK to cancel it. ",
      "name": "autocommit",
      "readonly": true,
      "restart_required": false,
      "type": "boolean",
      "value": "ON",
      "value_range": "ON|OFF"
    }
  ],
  "created": "2020-05-05T04:40:51+0800",
  "datastore_name": "ddm",
  "description": "Default parameter group for ddm-test",
  "id": "07fc12a8e0e94df7a3fcf53d0b5e1605pr01",
  "name": "default-ddm-test",
  "updated": "2020-05-05T04:40:51+0800"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
