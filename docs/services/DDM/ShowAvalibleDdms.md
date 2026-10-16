# ShowAvalibleDdms

查询可用于恢复的实例列表

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/backups/restorable-instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例 ID。
  --limit
    optional    integer    query    分页参数：每页多少条。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0。取值必须为数字，且不能为负数。
```

## 请求示例

```bash
hcloud DDM ShowAvalibleDdms --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instances.[N].instance_name
    string    实例名称。
  instances.[N].instance_id
    string    实例ID。
  instances.[N].status
    string    状态。
  instances.[N].available
    boolean    是否可用。
  instances.[N].unavailable_reason
    string    无法使用原因。
  instances.[N].vpc_name
    string    虚拟私有云名称。
  offset
    integer    **参数解释**：
    
    分页参数: 起始值。
    
    **取值范围**：
    
     大于等于0。
  limit
    integer    **参数解释**：
    
    分页参数: 每页记录数。
    
    **取值范围**：
    
    大于0且小于等于128。
  total
    integer    **参数解释**：
    
    总记录数。
    
    **取值范围**：
    
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```
### 错误响应示例（HTTP 400）

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
