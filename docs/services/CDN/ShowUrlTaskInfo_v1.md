# ShowUrlTaskInfo

查询刷新预热URL记录。如需此接口，请提交工单开通。

- 云服务：CDN（CDN）
- 接口版本：v1
- 请求方式：`GET /v1.0/cdn/contentgateway/url-tasks`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --end_time
    optional    integer    query    结束时间戳（毫秒），默认次日00:00。
  --file_type
    optional    string    query    文件类型，file:文件;directory:目录。
  --limit
    optional    integer    query    单次查询数据条数，上限为100。
  --offset
    optional    integer    query    偏移量：特定数据字段与起始数据字段位置的距离。
  --start_time
    optional    integer    query    起始时间戳（毫秒），默认当天00:00。
  --status
    optional    string    query    url状态，状态类型：processing：处理中；succeed：完成；failed：失败；waiting：等待；refreshing：刷新中; preheating : 预热中。
  --task_type
    optional    string    query    任务类型，REFRESH：刷新任务；PREHEATING：预热任务。
  --url
    optional    string    query    刷新预热url。
```

## 请求示例

1. 执行 `hcloud CDN ShowUrlTaskInfo/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN ShowUrlTaskInfo/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "end_time": 1,
    "file_type": "value",
    "limit": 1,
    "offset": 1,
    "start_time": 1,
    "status": "value",
    "task_type": "value",
    "url": "value"
  }
}
```

```bash
hcloud CDN ShowUrlTaskInfo/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    查询结果总数。
  count
    integer    当前查询到的总页数。
  result.[N].id
    integer    url id。
  result.[N].url
    string    url具体值。
  result.[N].status
    string    url状态，状态类型：processing：处理中；succeed：完成；failed：失败；waiting：等待；refreshing：刷新中; preheating : 预热中。
  result.[N].type
    string    任务类型，REFRESH：刷新任务；PREHEATING：预热任务。
  result.[N].task_id
    integer    任务id。
  result.[N].modify_time
    integer    修改时间戳（毫秒）。
  result.[N].create_time
    integer    创建时间戳（毫秒）。
  result.[N].file_type
    string    文件类型，directory：目录，或file：文件。
  result.[N].mode
    string    目录刷新方式，all：刷新目录下全部资源；detect_modify_refresh：刷新目录下已变更的资源，默认值为all。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 10,
  "result": [
    {
      "create_time": 1652325740318,
      "file_type": "file",
      "id": 8992619,
      "modify_time": 1652325742000,
      "status": "SUCCEED",
      "task_id": 407354,
      "type": "REFRESH",
      "url": "https://scxximwp.qqeixmbe.com/test.jpg"
    },
    {
      "create_time": 1652325708268,
      "file_type": "file",
      "id": 8992618,
      "modify_time": 1652325711000,
      "status": "SUCCEED",
      "task_id": 407353,
      "type": "REFRESH",
      "url": "https://obut8gmc.qqeixmbe.com/test.jpg"
    },
    {
      "create_time": 1652325708268,
      "file_type": "file",
      "id": 8992617,
      "modify_time": 1652325711000,
      "status": "SUCCEED",
      "task_id": 407353,
      "type": "REFRESH",
      "url": "https://scxximwp.qqeixmbe.com/test.jpg"
    },
    {
      "create_time": 1652325671917,
      "file_type": "file",
      "id": 8992616,
      "modify_time": 1652325672000,
      "status": "PROCESSING",
      "task_id": 407352,
      "type": "REFRESH",
      "url": "http://content-hw.autotest.com/autotest/DQCkkgmV"
    },
    {
      "create_time": 1652325671917,
      "file_type": "file",
      "id": 8992615,
      "modify_time": 1652325672000,
      "status": "PROCESSING",
      "task_id": 407352,
      "type": "REFRESH",
      "url": "http://content-hw.autotest.com/autotest/dQSF5jEx"
    },
    {
      "create_time": 1652325671917,
      "file_type": "file",
      "id": 8992614,
      "modify_time": 1652325672000,
      "status": "PROCESSING",
      "task_id": 407352,
      "type": "REFRESH",
      "url": "http://content-hw.autotest.com/autotest/quN2l1oh"
    },
    {
      "create_time": 1652325671917,
      "file_type": "file",
      "id": 8992613,
      "modify_time": 1652325672000,
      "status": "PROCESSING",
      "task_id": 407352,
      "type": "REFRESH",
      "url": "http://content-hw.autotest.com/autotest/Wgk3AKVu"
    },
    {
      "create_time": 1652325671917,
      "file_type": "file",
      "id": 8992612,
      "modify_time": 1652325672000,
      "status": "PROCESSING",
      "task_id": 407352,
      "type": "REFRESH",
      "url": "http://content-hw.autotest.com/autotest/jg1cv1vV"
    },
    {
      "create_time": 1652325671917,
      "file_type": "file",
      "id": 8992611,
      "modify_time": 1652325672000,
      "status": "PROCESSING",
      "task_id": 407352,
      "type": "REFRESH",
      "url": "http://content-hw.autotest.com/autotest/DTxFfv6f"
    },
    {
      "create_time": 1652325671917,
      "file_type": "file",
      "id": 8992610,
      "modify_time": 1652325672000,
      "status": "PROCESSING",
      "task_id": 407352,
      "type": "REFRESH",
      "url": "http://content-hw.autotest.com/autotest/g8QYHTY4"
    }
  ],
  "total": 31548
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
