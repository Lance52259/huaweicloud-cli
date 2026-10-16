# ListQualityTask

获取质量作业列表。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/quality/quality-tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --category_id
    optional    integer    query    目录ID
  --creator
    optional    string    query    创建人
  --end_time
    optional    integer    query    最近运行时间查询区间的结束时间,13位时间戳(精确到毫秒)
  --limit
    optional    integer    query    分页条数,最大值为100
  --name
    optional    string    query    name
  --offset
    optional    integer    query    分页偏移量,最小值0
  --schedule_status
    optional    string    query    调度状态 UNKNOWN:未知,NOT_START:未启动,SCHEDULING:调度中,FINISH_SUCCESS:正常结束,KILL:手动停止,RUNNING_EXCEPTION:运行失败
  --start_time
    optional    integer    query    最近运行时间查询区间的开始时间,13位时间戳(精确到毫秒)
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListQualityTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListQualityTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "category_id": 1,
    "creator": "value",
    "end_time": 1,
    "limit": 1,
    "name": "value",
    "offset": 1,
    "schedule_status": "value",
    "start_time": 1
  }
}
```

```bash
hcloud DataArtsStudio ListQualityTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总条数
  resources.[N].id
    integer    id
  resources.[N].name
    string    name
  resources.[N].category_id
    integer    目录ID
  resources.[N].schedule_status
    string    调度状态 UNKNOWN:未知,NOT_START:未启动,SCHEDULING:调度中,FINISH_SUCCESS:正常结束,KILL:手动停止,RUNNING_EXCEPTION:运行失败
  resources.[N].schedule_period
    string    调度周期 MINUTE:按分钟调度,HOUR:按小时调度,DAY:按天调度,WEEK:按周调度
  resources.[N].schedule_interval
    string    调度间隔 当调度周期为分钟、小时、天时，返回数值字符串，当调度周期为周时，返回具体的调度星期信息如（MONDAY,THURSDAY）
  resources.[N].create_time
    integer    创建时间,13位时间戳(精确到毫秒)
  resources.[N].last_run_time
    integer    最近运行时间,13位时间戳(精确到毫秒)
  resources.[N].creator
    string    创建者
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "resources": [
    {
      "category_id": 1012384968858652700,
      "create_time": 1661413102000,
      "creator": "ei",
      "id": 1012385458115825700,
      "last_run_time": 1661413281000,
      "name": "test",
      "schedule_interval": null,
      "schedule_period": null,
      "schedule_status": "NOT_START"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
