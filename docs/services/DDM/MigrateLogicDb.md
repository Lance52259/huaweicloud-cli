# MigrateLogicDb

分片变更

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/databases/{{db_name}}/migration`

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
  --data_nodes.[N].id
    required    string    body    实例id。
  --data_nodes.[N].password
    required    string    body    实例账号密码。
  --data_nodes.[N].user
    required    string    body    实例账号。
  --new_shard_number
    required    string    body    新分片数。
  --is_exclusive
    optional    boolean    body    是否独占。
  --switch_route_begin_time
    optional    string    body    路由切换开始时间。
  --switch_route_end_time
    optional    string    body    路由切换结束时间。
```

## 请求示例

1. 执行 `hcloud DDM MigrateLogicDb --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDM MigrateLogicDb --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "data_nodes": [
      {
        "id": "value",
        "password": "value",
        "user": "value"
      }
    ],
    "is_exclusive": true,
    "new_shard_number": "value",
    "switch_route_begin_time": "value",
    "switch_route_end_time": "value"
  },
  "path": {
    "db_name": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DDM MigrateLogicDb --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    **参数解释**：
    
    工作流ID。
    
    **取值范围**：
    
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "0b063c71-364f-4012-95c9-576dfedf350"
}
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
