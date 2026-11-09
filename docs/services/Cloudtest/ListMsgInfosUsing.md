# ListMsgInfosUsing

成功返回MsgInfo的详细信息列表，返回值为Model的List

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v2/projects/{{service_id}}/dashboards/alarm/msgs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --service_id
    required    string    path    服务id
  --alert_types.[N]
    optional    array<string>    body    告警类型
  --case_id
    optional    string    body    用例id
  --case_name
    optional    string    body    用例名
  --end_time
    optional    integer    body    结束时间
  --page_num
    optional    integer    body    页码
  --page_size
    optional    integer    body    分页大小
  --send_alert_type
    optional    string    body    发送类型
  --start_time
    optional    integer    body    开始时间
  --task_id
    optional    string    body    任务id
  --task_name
    optional    string    body    任务名
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest ListMsgInfosUsing --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest ListMsgInfosUsing --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "alert_types": [
      {}
    ],
    "case_id": "string",
    "case_name": "string",
    "end_time": 0,
    "page_num": 0,
    "page_size": 0,
    "send_alert_type": "LEVEL_ALERT",
    "start_time": 0,
    "task_id": "6ad534ff055847c4a18dc9af9352c106",
    "task_name": "test"
  },
  "path": {
    "service_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest ListMsgInfosUsing --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  list.[N].alert_channels
    string    告警渠道
  list.[N].alert_groups
    string    告警分组
  list.[N].alert_level
    integer    告警级别
  list.[N].alert_num
    integer    总告警次数
  list.[N].alert_time
    string    告警时间
  list.[N].alert_type
    string    告警类型
  list.[N].content
    string    告警内容
  list.[N].id
    string    MsgInfo的id
  list.[N].link
    string    链接
  list.[N].location_names
    string    执行机区域
  list.[N].send_alert_type
    string    发送告警类型
  list.[N].sub_task_case_id
    string    子任务用例id
  list.[N].sub_task_case_start_time
    string    子任务用例开始时间
  list.[N].sub_task_id
    string    子任务id
  list.[N].sub_task_start_time
    string    子任务开始时间
  list.[N].task_id
    string    任务id
  list.[N].task_name
    string    任务名
  list.[N].test_case_id
    string    用例id
  list.[N].test_case_name
    string    用例名称
  list.[N].test_suite_type
    integer    测试套类型
  page_num
    integer    页码
  page_size
    integer    分页大小
  total_page
    integer    总页数
  total_size
    integer    总条数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "list": [
    {
      "alert_channels": "string",
      "alert_groups": "string",
      "alert_level": 0,
      "alert_num": 0,
      "alert_time": "string",
      "alert_type": "1",
      "content": "string",
      "id": "string",
      "link": "string",
      "location_names": "string",
      "send_alert_type": "LEVEL_ALERT",
      "sub_task_case_id": "string",
      "sub_task_case_start_time": "string",
      "sub_task_id": "string",
      "sub_task_start_time": "string",
      "task_id": "string",
      "task_name": "string",
      "test_case_id": "string",
      "test_case_name": "string",
      "test_suite_type": 0
    }
  ],
  "page_num": 1,
  "page_size": 10,
  "total_page": 10,
  "total_size": 100
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
