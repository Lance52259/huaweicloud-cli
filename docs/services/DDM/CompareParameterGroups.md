# CompareParameterGroups

比较参数组V3

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`PUT /v3/{{project_id}}/configurations/diff`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --source_id
    required    string    body    **参数解释**：
    
    源参数组ID。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --target_id
    required    string    body    **参数解释**：
    
    目标参数组ID。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
```

## 请求示例

```bash
hcloud DDM CompareParameterGroups --cli-profile=profileName --project_id=value --source_id=value --target_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  source_id
    string    **参数解释**：
    
    源参数组ID。
    
    **参数范围**：
    
    只能由英文字母、数字组成，长度为36个字符。
  source_name
    string    **参数解释**：
    
    源参数组名称。
    
    **参数范围**：
    
    不涉及。
  target_id
    string    **参数解释**：
    
    目标参数组ID。
    
    **参数范围**：
    
    只能由英文字母、数字组成，长度为36个字符。
  target_name
    string    **参数解释**：
    
    目标参数组名称。
    
    **参数范围**：
    
    不涉及。
  parameters.[N].name
    string    **参数解释**：
    
    参数名称。
    
    **参数范围**：
    
    不涉及。
  parameters.[N].source_value
    string    **参数解释**：
    
    源参数值。
    
    **参数范围**：
    
    不涉及。
  parameters.[N].target_value
    string    **参数解释**：
    
    目标参数值。
    
    **参数范围**：
    
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "parameters": [
    {
      "name": "ddl_flowcontrol_threshold",
      "source_value": "1005",
      "target_value": "10000"
    }
  ],
  "source_id": "849c450a43xxxxxxxxxxf33cff5f0717pr09",
  "source_name": "paramTemplate-test",
  "target_id": "8368f6642dxxxxxxxxxx9d683c00b7f0pr09",
  "target_name": "paramTemplate-2b7f"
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
