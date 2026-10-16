# ShowEntityConfiguration

获取指定实例的参数信息。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/configurations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，可以调用“查询实例列表和详情-QueryingInstancesandDetails”接口获取。如果未申请实例，可以调用“创建实例-CreatingaDBInstance”接口创建。
  --entity_id
    required    string    query    - 实例ID或组ID或节点ID。可以调用“查询实例列表和详情”接口获取。如果未申请实例，可以调用“创建实例”接口创建。
    - 当获取的实例类型是集群，如果获取的是shard组或者config组的参数模板，传值为组ID。如果获取的是mongos节点的参数模板，传值为节点ID。
    - 当获取的实例类型是副本集或单节点，传值为实例ID。
```

## 请求示例

```bash
hcloud DDS ShowEntityConfiguration --cli-profile=profileName --project_id=value --instance_id=value --entity_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  datastore_version
    string    数据库版本。
  datastore_name
    string    数据库类型。
  created
    string    创建时间，格式为"yyyy-MM-ddTHH:mm:ssZ"。其中，T指某个时间的开始；Z指时区偏移量
  updated
    string    更新时间，格式为"yyyy-MM-ddTHH:mm:ssZ"。其中，T指某个时间的开始；Z指时区偏移量
  parameters.[N].name
    string    参数名称。
  parameters.[N].value
    string    参数值。
  parameters.[N].value_range
    string    参数值范围。示例：Integer类型取值范围为0~1、Boolean类型取值为“true”或“false”。
  parameters.[N].restart_required
    boolean    参数是否需要重启。
    - 取值为“true”，需要重启。
    - 取值为“false”，不需要重启。
  parameters.[N].readonly
    boolean    是否只读。
    - 取值为“false”，非只读参数。
    - 取值为“true”，只读参数。
  parameters.[N].type
    string    参数类型，取值为“integer”，“string”，“boolean”，“float”或“list”。
  parameters.[N].description
    string    参数描述。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "configurations": {
    "created": "2017-01-01T10:00:00",
    "datastore_name": "mongos",
    "datastore_version": "4.0",
    "parameters": [
      {
        "description": "设置空闲游标的超期时间，DDS将删除空闲的游标",
        "name": "cursorTimeoutMillis",
        "readonly": false,
        "restart_required": false,
        "value": 600000,
        "value_range": "600000-1000000"
      }
    ],
    "updated": "2017-01-01T10:00:00"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
