# CreateDdmConfigurations

创建参数组

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/configurations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --description
    required    string    body    描述。
  --name
    required    string    body    名称。
  --values.{*}
    optional    string    body    **参数解释**：
    
    参数值对象，用户基于默认参数模板自定义的参数值。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - key：参数名称，如“contains_shard_key”，“connection_idle_timeout”。为空时不修改参数值。
    
    - value：参数值，如“6”，“20”。key不为空时value也不可为空。
    
    **默认取值**：
    
    不涉及。
```

## 请求示例

```bash
hcloud DDM CreateDdmConfigurations --cli-profile=profileName --project_id=value --description=value --name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    参数组id。
  name
    string    名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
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
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
