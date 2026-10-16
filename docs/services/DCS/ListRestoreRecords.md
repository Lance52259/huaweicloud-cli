# ListRestoreRecords

查询指定缓存实例的恢复记录列表。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/restores`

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
    optional    string    query    查询开始时间。格式：yyyyMMddHHmmss，如：20170718235959。
  --end_time
    optional    string    query    查询结束时间。格式：yyyyMMddHHmmss，如：20170718235959。
  --limit
    optional    integer    query    每页显示的条目数量。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0。
```

## 请求示例

1. 执行 `hcloud DCS ListRestoreRecords --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCS ListRestoreRecords --skeleton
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
hcloud DCS ListRestoreRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  restore_record_response.[N].backup_id
    string    备份记录ID。
  restore_record_response.[N].restore_id
    string    恢复记录ID。
  restore_record_response.[N].backup_name
    string    备份记录名称。
  restore_record_response.[N].updated_at
    string    恢复完成时间。
  restore_record_response.[N].restore_remark
    string    恢复备注信息。
  restore_record_response.[N].created_at
    string    恢复任务创建时间。
  restore_record_response.[N].progress
    string    恢复进度。
  restore_record_response.[N].error_code
    string    恢复失败后错误码
    * `dcs.08.0001` - 启动备份恢复工具失败。
    * `dcs.08.0002` - 执行超时。
    * `dcs.08.0003` - 删除桶失败。
    * `dcs.08.0004` - 获取ak/sk 失败。
    * `dcs.08.0005` - 创建桶失败。
    * `dcs.08.0006` - 查询备份数据大小失败。
    * `dcs.08.0007` - 恢复时同步数据失败。
    * `dcs.08.0008` - 自动备份任务未运行，实例正在运行其他任务。
  restore_record_response.[N].restore_name
    string    恢复记录名称。
  restore_record_response.[N].backup_remark
    string    备份备注信息。
  restore_record_response.[N].status
    string    恢复状态。
    - waiting：等待中
    - restoring：恢复中
    - succeed：恢复成功
    - failed：恢复失败
  total_num
    integer    返回记录数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "restore_record_response": [
    {
      "backup_id": "f4823e9e-fe9b-4ffd-be79-4e5d6de272bb",
      "backup_name": "backup_20170718000002",
      "backup_remark": {},
      "created_at": "2017-07-18T21:41:20.721Z",
      "error_code": {},
      "progress": "100.00",
      "restore_id": "a6155972-800c-4170-a479-3231e907d2f6",
      "restore_name": "restore_20170718214120",
      "restore_remark": "doctest",
      "status": "succeed",
      "updated_at": "2017-07-18T21:41:35.182Z"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
