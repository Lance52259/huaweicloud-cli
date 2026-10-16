# ListAvailableRdsForMigrate

查询分片变更可选取的数据节点实例列表

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/databases/{{db_name}}/migration/available-data-nodes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --db_name
    required    string    path    逻辑库名称
  --instance_id
    required    string    path    DDM实例ID
  --limit
    optional    integer    query    分页参数：每页多少条。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0。取值必须为数字，且不能为负数。
```

## 请求示例

1. 执行 `hcloud DDM ListAvailableRdsForMigrate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDM ListAvailableRdsForMigrate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "db_name": "value",
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud DDM ListAvailableRdsForMigrate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data_nodes.[N].id
    string    实例id。
  data_nodes.[N].status
    string    实例状态。
  data_nodes.[N].name
    string    实例名称。
  data_nodes.[N].engine_name
    string    引擎名称。
  data_nodes.[N].engine_version
    string    引擎版本。
  data_nodes.[N].private_ip
    string    私有ip。
  data_nodes.[N].port
    integer    端口。
  data_nodes.[N].time_zone
    string    时区。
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
