# ShowConfigurationParameter

获取指定参数模板的参数信息。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/configurations/{{config_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --config_id
    required    string    path    **参数解释：**
    参数模板ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud DDS ShowConfigurationParameter --cli-profile=profileName --project_id=value --config_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释：**
    参数模板ID。
    **取值范围：**
    不涉及。
  name
    string    **参数解释：**
    参数模板名称。
    **取值范围：**
    不涉及。
  datastore_version
    string    **参数解释：**
    数据库版本。
    **取值范围：**
    不涉及。
  datastore_name
    string    **参数解释：**
    数据库类型。
    **取值范围：**
    不涉及。
  description
    string    **参数解释：**
    参数模板描述。
    **取值范围：**
    不涉及。
  created
    string    **参数解释：**
    创建时间，格式为“yyyy-MM-ddTHH:mm:ssZ”。
    其中，T指某个时间的开始；Z指时区偏移量。
    **取值范围：**
    不涉及。
  updated
    string    **参数解释：**
    更新时间，格式为“yyyy-MM-ddTHH:mm:ssZ”。
    其中，T指某个时间的开始；Z指时区偏移量。
    **取值范围：**
    不涉及。
  parameters.[N].name
    string    **参数解释：**
    参数名称。
    **取值范围：**
    不涉及。
  parameters.[N].value
    string    **参数解释：**
    参数值。
    **取值范围：**
    不涉及。
  parameters.[N].description
    string    **参数解释：**
    参数描述。
    **取值范围：**
    不涉及。
  parameters.[N].type
    string    **参数解释：**
    参数类型。
    **取值范围：**
    - integer
    - string
    - boolean
    - float
    - list
  parameters.[N].value_range
    string    **参数解释：**
    参数值范围。
    **取值范围：**
    - integer取值0-1。
    - boolean取值true/false等。
  parameters.[N].restart_required
    boolean    **参数解释：**
    参数是否需要重启。
    **取值范围：**
    - 取值为“true”，需要重启。
    - 取值为“false”，不需要重启。
  parameters.[N].readonly
    boolean    **参数解释：**
    是否只读
    **取值范围：**
    - 取值为“true”，只读参数。
    - 取值为“false”，非只读参数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created": "2017-01-01T10:00:00",
  "datastore_name": "mongodb",
  "datastore_version": "4.0",
  "description": "",
  "id": "07fc12a8e0e94df7a3fcf53d0b5e1605pr01",
  "name": "paramsGroup-test",
  "parameters": [
    {
      "description": "设置空闲游标的超期时间，DDS将删除空闲的游标",
      "name": "cursorTimeoutMillis",
      "readonly": false,
      "restart_required": false,
      "type": "integer",
      "value": 600000,
      "value_range": "600000-1000000"
    }
  ],
  "updated": "2017-01-01T10:00:00"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
