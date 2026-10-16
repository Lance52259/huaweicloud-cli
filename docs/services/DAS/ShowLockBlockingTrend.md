# ShowLockBlockingTrend

查询锁阻塞趋势列表。
仅支持SQLServer实例。

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/lock-blocking/get-lock-blocking-trend`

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
  --end_time
    required    integer    query    结束时间戳（Unix timestamp），单位：毫秒。
  --start_time
    required    integer    query    开始时间戳（Unix timestamp），单位：毫秒。
```

## 请求示例

1. 执行 `hcloud DAS ShowLockBlockingTrend --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ShowLockBlockingTrend --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_time": 1,
    "start_time": 1
  }
}
```

```bash
hcloud DAS ShowLockBlockingTrend --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  interval_millis
    integer    时间间隔（ms）
  trend_list.[N].collect_time
    integer    采集时间
  trend_list.[N].total_lock_blocking_count
    integer    锁阻塞总数
  trend_list.[N].async_io_completion_count
    integer    ASYNC_IO_COMPLETION数量
  trend_list.[N].async_network_io_count
    integer    ASYNC_NETWORK_IO数量
  trend_list.[N].cxconsumer_count
    integer    CXCONSUMER数量
  trend_list.[N].cxpacket_count
    integer    CXPACKET数量
  trend_list.[N].dtc_count
    integer    DTC数量
  trend_list.[N].lck_m_bu_count
    integer    LCK_M_BU数量
  trend_list.[N].lck_m_is_count
    integer    LCK_M_IS数量
  trend_list.[N].lck_m_iu_count
    integer    LCK_M_IU数量
  trend_list.[N].lck_m_ix_count
    integer    LCK_M_IX数量
  trend_list.[N].other_count
    integer    其他锁阻塞数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "interval_millis": 3600000,
  "trend_list": [
    {
      "async_io_completion_count": 0,
      "async_network_io_count": 0,
      "collect_time": 1766995200000,
      "cxconsumer_count": 0,
      "cxpacket_count": 0,
      "dtc_count": 0,
      "lck_m_bu_count": 0,
      "lck_m_is_count": 0,
      "lck_m_iu_count": 0,
      "lck_m_ix_count": 0,
      "other_count": 4,
      "total_lock_blocking_count": 4
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
