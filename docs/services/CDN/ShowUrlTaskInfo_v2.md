# ShowUrlTaskInfo

查询刷新预热URL记录。如需此接口，请提交工单开通。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`GET /v1.0/cdn/contentgateway/url-tasks`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --end_time
    optional    integer    query    查询结束时间戳（毫秒），不传默认次日00:00，需与开始时间戳同时指定，时间跨度不能超过24小时。
  --file_type
    optional    string    query    文件类型，file:文件;directory:目录。
  --limit
    optional    integer    query    单次查询数据条数，上限为100，默认为10。
  --offset
    optional    integer    query    偏移量：特定数据字段与起始数据字段位置的距离，默认为0。
  --start_time
    optional    integer    query    查询起始时间戳（毫秒），不传默认当天00:00，需与结束时间戳同时指定，时间跨度不能超过24小时。
  --status
    optional    string    query    url状态，状态类型：processing：处理中；succeed：完成；failed：失败；waiting：等待；refreshing：刷新中; preheating : 预热中。
  --task_type
    optional    string    query    任务类型，REFRESH：刷新任务；PREHEATING：预热任务。
  --url
    optional    string    query    刷新预热url。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CDN ShowUrlTaskInfo/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN ShowUrlTaskInfo/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CDN ShowUrlTaskInfo/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    查询结果总数。
  count
    integer    当前页查询到的总数。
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
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
