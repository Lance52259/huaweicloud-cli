# CreateHistoryTransactionExportTask

DAS收集历史事务开关打开后，支持创建一次性导出指定时间范围内的历史事务数据任务。

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/transaction/{{instance_id}}/create-export-task`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。en-us：英文。 zh-cn：中文。
  --instance_id
    required    string    path    实例ID。
  --bucket_name
    required    string    body    OBS桶名
  --end_at
    required    integer    body    结束时间(Unix timestamp),单位:毫秒。
  --start_at
    required    integer    body    开始时间(Unix timestamp),单位:毫秒。
  --file_path
    optional    string    body    OBS文件目录
  --last_sec_max
    optional    integer    body    持续时间上限
  --last_sec_min
    optional    integer    body    持续时间下限
  --order
    optional    string    body    排序字段。 - collectTime 收集时间 - occurrenceTime 发生时间 - lastSec 事务持续时间 - waitLockStructCount 持有锁数量 - holdLockStructCount 等待锁数量
  --order_by
    optional    string    body    排序规则。 - asc 升序 - desc 降序
  --time_zone
    optional    string    body    时区
```

## 请求示例

1. 执行 `hcloud DAS CreateHistoryTransactionExportTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS CreateHistoryTransactionExportTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bucket_name": "value",
    "end_at": 1,
    "file_path": "value",
    "last_sec_max": 1,
    "last_sec_min": 1,
    "order": "value",
    "order_by": "value",
    "start_at": 1,
    "time_zone": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS CreateHistoryTransactionExportTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    integer    导出任务id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
