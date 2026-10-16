# ShowRedistributionParameters

查询重分布参数设置模板。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/redistribution-parameters`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
    - zh-cn 
    - en-us
    
    **默认取值**:
    en-us
```

## 请求示例

```bash
hcloud GaussDBforopenGauss ShowRedistributionParameters --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  expansion_parameters.[N].name
    string    **参数解释**:
    参数名称。
    **取值范围**:
    不涉及。
  expansion_parameters.[N].value
    string    **参数解释**:
    参数值。
    **取值范围**:
    不涉及。
  expansion_parameters.[N].restart_required
    boolean    **参数解释**:
    修改参数是否需要重启。
    **取值范围**:
    - true：需要重启。
    - false：不需要重启。
  expansion_parameters.[N].value_range
    string    **参数解释**:
    参数取值范围。
    **取值范围**:
    不涉及。
  expansion_parameters.[N].type
    string    **参数解释**:
    参数类型。
    **取值范围**:
    - integer：整数。
    - boolean：布尔类型。
    - string：字符串类型。
  expansion_parameters.[N].description
    string    **参数解释**:
    参数解释。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "expansion_parameters": [
    {
      "description": "重分布并发数，扩容前设置生效。",
      "name": "redis_parallel_jobs",
      "restart_required": false,
      "type": "integer",
      "value": "",
      "value_range": "1-8"
    },
    {
      "description": "重分布group多表扩容并行索引创建并发度，单位：个。",
      "name": "redis_resource_level",
      "restart_required": false,
      "type": "string",
      "value": "",
      "value_range": "l|m|h|f"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
