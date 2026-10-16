# ListSqlBlack

查询sql黑名单

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/databases/{{logic_db_name}}/sql-black-list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**：
    
    实例ID，此参数是实例的唯一标识。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in09，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --logic_db_name
    required    string    path    **参数解释**：
    
    逻辑库名称。
    
    **约束限制**：
    
    不涉及
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
```

## 请求示例

```bash
hcloud DDM ListSqlBlack --cli-profile=profileName --project_id=value --instance_id=value --logic_db_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  sql_black_list_full_check
    string    **参数解释**：
    
    全量匹配sql黑名单。
    
    **参数范围**：
    
    不涉及。
  sql_black_list_prefix_check
    string    **参数解释**：
    
    前缀匹配sql黑名单。
    
    **参数范围**：
    
    不涉及。
  sql_black_list_regex_check
    string    **参数解释**：
    
    正则匹配sql黑名单。
    
    **参数范围**：
    
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "sql_black_list_full_check": "",
  "sql_black_list_prefix_check": "select",
  "sql_black_list_regex_check": ""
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
