# ListAlarms

该 API 用于查询服务器告警列表

- 云服务：CloudDC（CloudDC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/physicalservers/alarms`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --alarm_level
    optional    integer    query    告警级别，1为紧急，2为重要，3为次要，4为提示
  --alarm_record_id
    optional    string    query    告警记录ID,以ah开头，后跟22位由字母或数字组成的字符串
  --alarm_status
    optional    string    query    告警状态，ok为正常，alarm为告警，invalid为已失效
  --alarm_type
    optional    string    query    告警类型
  --from
    optional    string    query    产生告警开始时间，from 必须小于 to。
  --limit
    optional    integer    query    分页大小
  --offset
    optional    integer    query    分页游标
  --resource_id
    optional    string    query    告警资源ID,多值可以以逗号分割,
  --to
    optional    string    query    产生告警结束时间，from 必须小于 to。
```

## 请求示例

1. 执行 `hcloud CloudDC ListAlarms --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudDC ListAlarms --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "alarm_level": 1,
    "alarm_record_id": "value",
    "alarm_status": "value",
    "alarm_type": "value",
    "from": "value",
    "limit": 1,
    "offset": 1,
    "resource_id": "value",
    "to": "value"
  }
}
```

```bash
hcloud CloudDC ListAlarms --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  alarms.[N].alarm_record_id
    string    告警记录ID
  alarms.[N].alarm_id
    string    告警ID
  alarms.[N].alarm_name
    string    告警名称
  alarms.[N].alarm_status
    string    告警状态
  alarms.[N].alarm_level
    integer    告警级别
  alarms.[N].begin_time
    integer    告警开始时间，Unix时间戳
  alarms.[N].end_time
    integer    告警结束时间，Unix时间戳
  alarms.[N].last_alarm_time
    integer    最后一次告警时间，Unix时间戳
  alarms.[N].metric.metric_name
    string    资源的监控指标名称，必须以字母开头，只能包含0-9/a-z/A-Z/_，字符长度最短为1，最大为64；如：弹性云服务器中的监控指标cpu_util，表示弹性服务器的CPU使用率；文档数据库中的指标mongo001_command_ps，表示command执行频率；各服务的指标名称可查看：[服务指标名称](https://support.huaweicloud.com/usermanual-ces/zh-cn_topic_0202622212.html)。
  alarms.[N].metric.dimensions.[N].name
    string    资源维度，如：弹性云服务器，则维度为instance_id；目前最大支持4个维度，各服务资源的指标维度名称可查看：[服务指标维度](https://support.huaweicloud.com/usermanual-ces/zh-cn_topic_0202622212.html)。
  alarms.[N].metric.dimensions.[N].value
    string    资源维度值，为资源的实例ID，如：4270ff17-aba3-4138-89fa-820594c39755。
  count
    integer    告警总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "alarms": [
    {
      "alarm_id": "string",
      "alarm_level": 0,
      "alarm_name": "string",
      "alarm_record_id": "string",
      "alarm_status": "string",
      "begin_time": 0,
      "end_time": 0,
      "last_alarm_time": 0,
      "metric": {
        "dimensions": [
          {
            "name": "string",
            "value": "string"
          }
        ],
        "metric_name": "string"
      }
    }
  ],
  "count": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
