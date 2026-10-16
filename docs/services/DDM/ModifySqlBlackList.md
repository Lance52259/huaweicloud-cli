# ModifySqlBlackList

修改sql黑名单V3

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/databases/{{logic_db_name}}/sql-black-list`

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
  --instance_id
    optional    string    body    **参数解释**：
    
    实例ID，此参数是实例的唯一标识。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in09，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --logic_db_name
    optional    string    body    **参数解释**：
    
    逻辑库名称。
    
    **约束限制**：
    
    不涉及
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --project_id
    optional    string    body    **参数解释**：
    
    租户在某一Region下的project ID。
    
    获取方法请参见[获取项目ID](https://support.huaweicloud.com/api-ddm/ddm_api_01_0063.html)。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，且长度为32个字符。
    
    **默认取值**：
    
    不涉及。
  --request_id
    optional    string    body    **参数解释**：
    
    请求ID。
    
    **约束限制**：
    
    不涉及
    
    **取值范围**：
    
    只能由英文字母、数字组成。
    
    **默认取值**：
    
    不涉及。
  --sql_black_list_full_check
    optional    string    body    **参数解释**：
    
    全量匹配sql黑名单。
    
    **约束限制**：
    
    不涉及
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --sql_black_list_prefix_check
    optional    string    body    **参数解释**：
    
    前缀匹配sql黑名单。
    
    **约束限制**：
    
    不涉及
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --sql_black_list_regex_check
    optional    string    body    **参数解释**：
    
    正则匹配sql黑名单。
    
    **约束限制**：
    
    不涉及
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
```

## 请求示例

1. 执行 `hcloud DDM ModifySqlBlackList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDM ModifySqlBlackList --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "instance_id": "value",
    "logic_db_name": "value",
    "project_id": "value",
    "request_id": "value",
    "sql_black_list_full_check": "value",
    "sql_black_list_prefix_check": "value",
    "sql_black_list_regex_check": "value"
  },
  "path": {
    "instance_id": "value",
    "logic_db_name": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DDM ModifySqlBlackList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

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

### 成功响应示例（HTTP 202）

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
