# CreateHistoryTransactionExportTask

DAS收集历史事务开关打开后，支持创建一次性导出指定时间范围内的历史事务数据任务。

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/transaction/{{instance_id}}/create-export-task`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DAS CreateHistoryTransactionExportTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS CreateHistoryTransactionExportTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "bucket_name": "string",
    "end_at": 0,
    "file_path": "string",
    "last_sec_max": 0,
    "last_sec_min": 0,
    "order": "collectTime",
    "order_by": "asc",
    "start_at": 0,
    "time_zone": "string"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DAS CreateHistoryTransactionExportTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
