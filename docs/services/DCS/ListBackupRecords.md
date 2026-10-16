# ListBackupRecords

查询指定缓存实例的备份信息列表。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/backups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --begin_time
    optional    string    query    查询开始时间，时间为UTC时间。格式：yyyyMMddHHmmss，如：20170718235959。
  --end_time
    optional    string    query    查询结束时间，时间为UTC时间。格式：yyyyMMddHHmmss，如：20170718235959。
  --limit
    optional    integer    query    每页显示的条目数量。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0。
```

## 请求示例

1. 执行 `hcloud DCS ListBackupRecords --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCS ListBackupRecords --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "begin_time": "value",
    "end_time": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud DCS ListBackupRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    返回记录数。
  backup_record_response.[N].backup_id
    string    备份记录ID。
  backup_record_response.[N].period
    string    备份执行时间段。
  backup_record_response.[N].backup_name
    string    备份记录名称。
  backup_record_response.[N].instance_id
    string    实例ID。
  backup_record_response.[N].size
    integer    备份文件大小（Byte）。
  backup_record_response.[N].backup_type
    string    备份类型。
    - manual：表示备份类型为手动备份
    - auto：表示备份类型为自动备份
  backup_record_response.[N].created_at
    string    备份任务创建时间。
  backup_record_response.[N].updated_at
    string    备份完成时间。
  backup_record_response.[N].progress
    string    备份进度。
  backup_record_response.[N].error_code
    string    备份失败后错误码
    * `dcs.08.0001` - 启动备份恢复工具失败。
    * `dcs.08.0002` - 执行超时。
    * `dcs.08.0003` - 删除桶失败。
    * `dcs.08.0004` - 获取ak/sk 失败。
    * `dcs.08.0005` - 创建桶失败。
    * `dcs.08.0006` - 查询备份数据大小失败。
    * `dcs.08.0007` - 恢复时同步数据失败。
    * `dcs.08.0008` - 自动备份任务未运行，实例正在运行其他任务。
  backup_record_response.[N].remark
    string    备份缓存实例的备注信息。
  backup_record_response.[N].status
    string    备份状态。
    - waiting：等待中。
    - backuping：备份中。
    - succeed：备份成功。
    - failed：备份失败。
    - expired：备份文件过期。
    - deleted：已手动删除备份文件。
  backup_record_response.[N].is_support_restore
    string    是否可以进行恢复操作，取值为TRUE或FALSE。
  backup_record_response.[N].backup_format
    string    备份类型。
  backup_record_response.[N].execution_at
    string    执行时间.
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "backup_record_response": [
    {
      "backup_format": "aof",
      "backup_id": "4631832a-14c6-45b0-a0b3-3abd8f591ad1",
      "backup_name": "backup_20190510163116",
      "backup_type": "manual",
      "created_at": "2019-05-10T08:31:16.166Z",
      "error_code": {},
      "execution_at": "2019-05-10T08:31:21.461Z",
      "instance_id": "5560df16-cebf-4473-95c4-d1b573c16e79",
      "is_support_restore": "TRUE",
      "period": {},
      "progress": "100.00",
      "remark": "001",
      "size": 880232,
      "status": "succeed",
      "updated_at": "2019-05-10T08:32:30.546Z"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
