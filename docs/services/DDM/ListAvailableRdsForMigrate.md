# ListAvailableRdsForMigrate

查询分片变更可选取的数据节点实例列表

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/databases/{{db_name}}/migration/available-data-nodes`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DDM ListAvailableRdsForMigrate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDM ListAvailableRdsForMigrate --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DDM ListAvailableRdsForMigrate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
