# ShowInstanceParamGroupDetail

获取指定实例的参数模板。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3.2/{{project_id}}/instances/{{instance_id}}/configurations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --instance_id
    required    string    path    **参数解释**:
    实例ID，此参数是用户创建实例的唯一标识。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
```

## 请求示例

```bash
hcloud GaussDBforopenGauss ShowInstanceParamGroupDetail --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释**:
    实例对应参数组ID。
    **取值范围**:
    不涉及。
  datastore_version
    string    **参数解释**:
    引擎版本。
    **取值范围**:
    不涉及。
  datastore_name
    string    **参数解释**:
    引擎名称。
    **取值范围**:
    不涉及。
  created
    string    **参数解释**:
    创建时间，格式为"yyyy-MM-dd HH:mm:ss"。
    **取值范围**:
    不涉及。
  updated
    string    **参数解释**:
    更新时间，格式为"yyyy-MM-dd HH:mm:ss"。
    **取值范围**:
    不涉及。
  configuration_parameters.[N].name
    string    参数名称。
  configuration_parameters.[N].value
    string    参数值。
  configuration_parameters.[N].restart_required
    boolean    修改该参数是否需要重启实例。
  configuration_parameters.[N].readonly
    boolean    **参数解释**:
    该参数的value值是否为只读，无法直接修改。
    **取值范围**:
    - true：该参数的value值只读，不允许用户直接修改。
    - false：允许修改。
  configuration_parameters.[N].value_range
    string    参数取值范围。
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
      "description": "是否开启时序数据库特性。",
      "name": "cn:enable_tsdb",
      "restart_required": false,
      "type": "integer",
      "value": "on",
      "value_range": "on,off"
    }
  ],
  "created": "2018-10-11 11:40:44",
  "datastore_name": "GaussDB",
  "datastore_version": "V2.0-1.4",
  "id": "74d4ef9b8f5a4ee6bac4f8858b638082pr14",
  "updated": "2018-10-11 11:40:44"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
