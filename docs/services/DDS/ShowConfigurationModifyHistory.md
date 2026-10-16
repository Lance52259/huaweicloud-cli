# ShowConfigurationModifyHistory

查询参数模板修改历史。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/configurations/{{config_id}}/histories`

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
  --limit
    optional    integer    query    **参数解释：**
    查询个数上限值。
    **约束限制：**
    不传该参数时，默认查询前100条信息。
    **取值范围：**
    1~100。
    **默认取值：**
    100。
  --offset
    optional    integer    query    **参数解释：**
    索引位置，偏移量。
    **约束限制：**
    从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询）。 取值必须为数字，不能为负数。
    **取值范围：**
    不涉及。
    **默认取值：**
    0。
```

## 请求示例

```bash
hcloud DDS ShowConfigurationModifyHistory --cli-profile=profileName --project_id=value --config_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  histories.[N].parameter_name
    string    **参数解释：**
    参数名称。
    **取值范围：**
    不涉及。
  histories.[N].old_value
    string    **参数解释：**
    修改前的值。
    **取值范围：**
    不涉及。
  histories.[N].new_value
    string    **参数解释：**
    修改后的值。
    **取值范围：**
    不涉及。
  histories.[N].updated_at
    string    **参数解释：**
    修改时间，格式为"yyyy-MM-ddTHH:mm:ssZ"。其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "histories": [
    {
      "new_value": "350",
      "old_value": "500",
      "parameter_name": "rateLimit.mbps",
      "updated_at": "2022-06-07T09:25:45+0000"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
