# ListBackups

获取备份列表

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/backups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --backup_name
    optional    string    query    备份名称。
  --instance_id
    optional    string    query    实例ID。
  --instance_name
    optional    string    query    实例名称。
  --limit
    optional    integer    query    分页参数：每页多少条。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0。取值必须为数字，且不能为负数。
```

## 请求示例

1. 执行 `hcloud DDM ListBackups --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDM ListBackups --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "backup_name": "value",
    "instance_id": "value",
    "instance_name": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud DDM ListBackups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    备份总数。
  offset
    integer    分页参数起始值。
  limit
    integer    分页参数每页多少条。
  backups.[N].id
    string    备份ID。
  backups.[N].name
    string    备份名称。
  backups.[N].description
    string    描述。
  backups.[N].status
    string    状态。
  backups.[N].instance_id
    string    实例ID。
  backups.[N].instance_name
    string    实例名称。
  backups.[N].instance_status
    string    实例状态。
  backups.[N].file_size
    number    文件大小。
  backups.[N].created
    string    创建时间。
  backups.[N].updated
    string    更新时间。
  backups.[N].backup_type
    string    备份类型。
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
