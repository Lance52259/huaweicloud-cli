# ListClusterConfigurationsParameter

查询集群所关联的参数组。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/configurations/{{configuration_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    **参数解释**：
    集群ID。获取方法请参见[获取集群ID](dws_02_00068.xml)。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --configuration_id
    required    string    path    **参数解释**：
    参数组ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud DWS ListClusterConfigurationsParameter --cli-profile=profileName --project_id=value --cluster_id=value --configuration_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  configurations.[N].name
    string    **参数解释**：
    参数名称。
    **取值范围**：
    不涉及。
  configurations.[N].values.[N].type
    string    **参数解释**：
    参数类型。包括：cn、dn。
    **取值范围**：
    cn、dn。
  configurations.[N].values.[N].value
    string    **参数解释**：
    参数值。
    **取值范围**：
    不涉及。
  configurations.[N].values.[N].default_value
    string    **参数解释**：
    参数默认值。
    **取值范围**：
    不涉及。
  configurations.[N].unit
    string    **参数解释**：
    参数单位。
    **取值范围**：
    不涉及。
  configurations.[N].type
    string    **参数解释**：
    参数类型。
    **取值范围**：
    包括boolean、string、integer、float、list。
  configurations.[N].readonly
    boolean    **参数解释**：
    是否只读。
    **取值范围**：
    不涉及。
  configurations.[N].value_range
    string    **参数解释**：
    参数值范围。
    **取值范围**：
    不涉及。
  configurations.[N].restart_required
    boolean    **参数解释**：
    是否需要重启。
    **取值范围**：
    不涉及。
  configurations.[N].description
    string    **参数解释**：
    参数描述。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "configurations": [
    {
      "description": "Specifies whether the informational constraint optimization execution plan can be used for an HDFS foreign table.",
      "name": "enable_constraint_optimization",
      "readonly": false,
      "restart_required": false,
      "type": "boolean",
      "unit": null,
      "value_range": "on|off",
      "values": [
        {
          "default_value": "on",
          "type": "cn",
          "value": "on"
        },
        {
          "default_value": "on",
          "type": "dn",
          "value": "on"
        }
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
