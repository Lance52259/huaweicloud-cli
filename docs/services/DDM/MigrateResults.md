# MigrateResults

查询分片变更任务详情

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/databases/{{db_name}}/migration/jobs/{{job_id}}`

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
  --job_id
    required    string    path    任务流id
```

## 请求示例

```bash
hcloud DDM MigrateResults --cli-profile=profileName --project_id=value --db_name=value --instance_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_name
    string    实例名称。
  original_shard_num
    integer    原始分片数。
  after_shard_num
    integer    现分片数。
  original_dn_info_list.[N].dn_instance_id
    string    rds实例id。
  original_dn_info_list.[N].dn_instance_name
    string    rds实例名称。
  after_dn_info_list.[N].dn_instance_id
    string    rds实例id。
  after_dn_info_list.[N].dn_instance_name
    string    rds实例名称。
  switch_route_is_manual
    boolean    是否手动切换路由。
  auto_switch_begin_time
    string    自动切换路由开始时间。
  auto_switch_end_time
    string    自动切换路由结束时间。
  node_id_for_migrate
    string    分片变更的节点。
  is_exclusive
    boolean    是否独占式。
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
