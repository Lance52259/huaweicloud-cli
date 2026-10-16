# ShowRelatedDns

查询实例在恢复时间点关联的数据节点

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/backups/related-dn`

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
```

## 请求示例

```bash
hcloud DDM ShowRelatedDns --cli-profile=profileName --project_id=value --instance_id=value --restore_time=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  related_data_nodes.[N].instance_id
    string    DN实例id。
  related_data_nodes.[N].instance_name
    string    DN实例名称。
  related_data_nodes.[N].instance_status
    string    DN实例状态。
  related_data_nodes.[N].data_volume_size
    number    磁盘大小。
  related_data_nodes.[N].version
    string    版本。
  related_data_nodes.[N].engine_name
    string    引擎名称。
  latest_restorable_time
    string    最近恢复时间点。
  offset
    integer    **参数解释**：
    
    分页参数: 起始值。
    
    **参数范围**：
    
     大于等于0。
  limit
    integer    **参数解释**：
    
    分页参数: 每页记录数。
    
    **参数范围**：
    
    大于0且小于等于128。
  total
    integer    **参数解释**：
    
    总记录数。
    
    **参数范围**：
    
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
