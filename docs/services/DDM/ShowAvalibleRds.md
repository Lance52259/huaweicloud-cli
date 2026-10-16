# ShowAvalibleRds

查询可用于时间点恢复的数据节点列表

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/backups/restorable-data-node`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例 ID。
  --restore_time
    required    string    query    恢复时间。
  --source_dn_instance_id
    required    string    query    源DN实例 ID。
  --target_instance_id
    required    string    query    目标实例 ID。
```

## 请求示例

1. 执行 `hcloud DDM ShowAvalibleRds --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDM ShowAvalibleRds --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "restore_time": "value",
    "source_dn_instance_id": "value",
    "target_instance_id": "value"
  }
}
```

```bash
hcloud DDM ShowAvalibleRds --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  target_data_nodes.[N].instance_name
    string    实例名称。
  target_data_nodes.[N].instance_id
    string    实例ID。
  target_data_nodes.[N].engine_name
    string    引擎名称。
  target_data_nodes.[N].status
    string    状态。
  target_data_nodes.[N].available
    boolean    是否可用。
  target_data_nodes.[N].unavailable_reason
    string    无法使用原因。
  target_data_nodes.[N].vpc_name
    string    虚拟私有云名称。
  target_data_nodes.[N].private_ip
    string    私有ip。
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
