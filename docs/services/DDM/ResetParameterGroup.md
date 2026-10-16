# ResetParameterGroup

更新参数组V3

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`PUT /v3/{{project_id}}/configurations/{{config_id}}`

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
  --values.{*}
    required    string    body    **参数解释**：
    
    修改的值。
    
    **约束限制**：
    
    不涉及
    
    **取值范围**：
    
    长度为1-64的a-z、A-Z、0-9、.、_ 和 -的字符。
    
    **默认取值**：
    
    不涉及。
  --description
    optional    string    body    **参数解释**：
    
    描述。
    
    **约束限制**：
    
    不涉及
    
    **取值范围**：
    
    0-256的不是!、<、>、=、&、" 或 ' 的字符。
    
    **默认取值**：
    
    不涉及。
  --name
    optional    string    body    **参数解释**：
    
    参数的名称。
    
    **约束限制**：
    
    不涉及
    
    **取值范围**：
    
    长度为1-64的a-z、A-Z、0-9、.、_ 和 -的字符。
    
    **默认取值**：
    
    不涉及。
```

## 请求示例

1. 执行 `hcloud DDM ResetParameterGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDM ResetParameterGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "name": "value",
    "values": {
      "{*}": "value"
    }
  },
  "path": {
    "config_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DDM ResetParameterGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  need_restart
    boolean    **参数解释**：
    
    是否需要重启。
    
    **参数范围**：
    
    false、true。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "need_restart": false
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
