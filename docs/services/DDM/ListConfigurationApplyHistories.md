# ListConfigurationApplyHistories

参数组应用记录V3

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/configurations/{{config_id}}/apply-histories`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --config_id
    required    string    path    **参数解释**：
    
    参数组ID。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --limit
    optional    integer    query    **参数解释**：
    
    分页参数: 每页记录数。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    大于0且小于等于128。
    
    **默认取值**：
    
    默认值是10。
  --offset
    optional    integer    query    **参数解释**：
    
    分页参数: 起始值。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    大于等于0。
    
    **默认取值**：
    
    默认值是0。
```

## 请求示例

```bash
hcloud DDM ListConfigurationApplyHistories --cli-profile=profileName --project_id=value --config_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  histories.[N].target_id
    string    **参数解释**：
    
    参数组ID。
    
    **参数范围**：
    
    不涉及。
  histories.[N].target_name
    string    **参数解释**：
    
    参数组的名称。
    
    **参数范围**：
    
    不涉及。
  histories.[N].apply_result
    string    **参数解释**：
    
    应用结果。
    
    **参数范围**：
    
    不涉及。
  histories.[N].applied_at
    string    **参数解释**：
    
    应用日期。
    
    **参数范围**：
    
    不涉及。
  histories.[N].error_message
    string    **参数解释**：
    
    实例应用参数组的报错信息，若实例应用参数组成功则返回空。
    
    **取值范围**：
    
    不涉及。
  total
    integer    **参数解释**：
    
    分页参数: 每页记录数。
    
    **参数范围**：
    
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "histories": [
    {
      "applied_at": 1767682787000,
      "apply_result": "SUCCESS",
      "error_code": "",
      "target_id": "59974b82e7xxxxxxxxxx9802d28bbe18in09",
      "target_name": "ddm-wy"
    },
    {
      "applied_at": 1767682787000,
      "apply_result": "SUCCESS",
      "error_code": "",
      "target_id": "59974b82e7xxxxxxxxxx9802d28bbe18in09",
      "target_name": "ddm-wy"
    }
  ],
  "total": 9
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
  "error_code": "DBS.200412",
  "error_msg": "Server failure."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
