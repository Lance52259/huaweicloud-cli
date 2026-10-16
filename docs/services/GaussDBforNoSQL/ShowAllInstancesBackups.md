# ShowAllInstancesBackups

根据指定条件查询备份列表。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/backups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    query    每页条数。
  --offset
    required    integer    query    分页页码。
  --backup_id
    optional    string    query    备份ID。
  --backup_type
    optional    string    query    备份类型。
  --begin_time
    optional    string    query    查询备份开始的时间，格式为“yyyy-mm-dd hh:mm:ss”。该时间为UTC时间。
  --datastore_type
    optional    string    query    引擎类型 不传该参数则查询所有的引擎。
  --end_time
    optional    string    query    查询备份开始的结束时间，格式为“yyyy-mm-dd hh:mm:ss”。该时间为UTC时间。
  --instance_id
    optional    string    query    实例ID 不传该参数则查询所有备份列表。
```

## 请求示例

1. 执行 `hcloud GaussDBforNoSQL ShowAllInstancesBackups --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforNoSQL ShowAllInstancesBackups --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "backup_id": "value",
    "backup_type": "value",
    "begin_time": "value",
    "datastore_type": "value",
    "end_time": "value",
    "instance_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud GaussDBforNoSQL ShowAllInstancesBackups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    总记录数。
  backups.[N].id
    string    备份ID。
  backups.[N].name
    string    备份名称。
  backups.[N].description
    string    备份描述信息。
  backups.[N].begin_time
    string    备份开始时间，格式为“yyyy-mm-dd hh:mm:ss”。该时间为UTC时间。
  backups.[N].end_time
    string    备份结束时间，格式为“yyyy-mm-dd hh:mm:ss”。该时间为UTC时间。
  backups.[N].status
    string    备份状态。
  backups.[N].size
    number    备份大小，单位：KB。
  backups.[N].type
    string    备份类型。
  backups.[N].instance_id
    string    实例ID。
  backups.[N].instance_name
    string    实例名称。
  backups.[N].datastore.type
    string    数据库类型。
  backups.[N].datastore.version
    string    数据库版本。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "backups": [
    {
      "begin_time": "2022-01-01 00:00:00",
      "datastore": {
        "type": "redis",
        "version": "5.0.4.0"
      },
      "description": "创建备份test",
      "end_time": "2022-01-01 01:00:00",
      "id": "042359855a184ce68cfe27deb5d5fdd8br12",
      "instance_id": "afab085da48748138eaaec11ed09fd30in12",
      "instance_name": "redis-ff23",
      "name": "backup-f698",
      "size": 1160.60254,
      "status": "COMPLETED",
      "type": "Manual"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
