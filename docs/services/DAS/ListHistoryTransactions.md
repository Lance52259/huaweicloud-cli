# ListHistoryTransactions

获取历史事务列表

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/transaction/{{instance_id}}/get-history-transaction-list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --end_at
    required    integer    query    采集结束时间（Unix timestamp，毫秒）
  --start_at
    required    integer    query    采集开始时间（Unix timestamp，毫秒）
  --last_sec_max
    optional    integer    query    持续时间上限
  --last_sec_min
    optional    integer    query    持续时间下限
  --order
    optional    string    query    排序字段
  --order_by
    optional    string    query    升序|降序
  --page_num
    optional    integer    query    页数
  --page_size
    optional    integer    query    页大小
```

## 请求示例

1. 执行 `hcloud DAS ListHistoryTransactions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListHistoryTransactions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_at": 1,
    "last_sec_max": 1,
    "last_sec_min": 1,
    "order": "value",
    "order_by": "value",
    "page_num": 1,
    "page_size": 1,
    "start_at": 1
  }
}
```

```bash
hcloud DAS ListHistoryTransactions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    历史事务总数
  transaction_info_list.[N].last_sec
    integer    事务持续时间
  transaction_info_list.[N].wait_locks
    integer    等待锁数量
  transaction_info_list.[N].hold_locks
    integer    持有锁数量
  transaction_info_list.[N].occurrence_time
    integer    发生时间
  transaction_info_list.[N].detail
    string    事务内容
  transaction_info_list.[N].collect_time
    integer    收集时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
