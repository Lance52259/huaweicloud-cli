# ListJobSchedules

查询数据库定时任务策略

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/db-job/schedules`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    查询记录数。默认为10，不能为负数，最小值为1，最大值为200。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
  --schedule_id
    optional    string    query    策略id
  --schedule_type
    optional    string    query    策略类型，snapshot:快照策略, sync:同步策略，默认查询所有类型
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RDS ListJobSchedules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ListJobSchedules --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "schedule_id": "value",
    "schedule_type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RDS ListJobSchedules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "schedules": [
    {
      "daily_frequency": {
        "active_end_time": "23:59:59",
        "active_start_time": "00:00:00",
        "freq_interval_unit": "minute",
        "freq_subday_interval": 1,
        "freq_subday_type": "multiple"
      },
      "duration": {
        "active_end_date": "2099-12-31",
        "active_start_date": "1990-01-01"
      },
      "frequency": {
        "freq_interval": 1,
        "freq_type": "daily"
      },
      "id": "569d69c2-53e5-4bef-a356-d7ea2ff6fa01",
      "schedule_type": "snapshot",
      "user_defined": false
    },
    {
      "daily_frequency": {
        "active_start_time": "02:00:00",
        "freq_subday_type": "once"
      },
      "duration": {
        "active_end_date": "2099-12-31",
        "active_start_date": "1990-01-01"
      },
      "frequency": {
        "freq_interval": 1,
        "freq_interval_weekly": [
          "Sunday"
        ],
        "freq_type": "weekly"
      },
      "id": "569d69c2-53e5-4bef-a356-d7ea2ff6fa04",
      "schedule_type": "snapshot",
      "user_defined": false
    },
    {
      "daily_frequency": {
        "active_start_time": "02:00:00",
        "freq_subday_type": "once"
      },
      "duration": {
        "active_end_date": "2099-12-31",
        "active_start_date": "1990-01-01"
      },
      "frequency": {
        "freq_interval": 1,
        "freq_interval_day_monthly": 1,
        "freq_type": "monthly_day"
      },
      "id": "569d69c2-53e5-4bef-a356-d7ea2ff6fa01",
      "schedule_type": "snapshot",
      "user_defined": false
    },
    {
      "daily_frequency": {
        "active_start_time": "02:00:00",
        "freq_subday_type": "once"
      },
      "duration": {
        "active_end_date": "2099-12-31",
        "active_start_date": "1990-01-01"
      },
      "frequency": {
        "freq_interval": 1,
        "freq_interval_monthly": "Sunday",
        "freq_relative_interval_monthly": "first",
        "freq_type": "monthly_week"
      },
      "id": "569d69c2-53e5-4bef-a356-d7ea2ff6fa01",
      "schedule_type": "snapshot",
      "user_defined": false
    }
  ],
  "total_count": 4
}
```
### 错误响应示例（HTTP default）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例名称已存在。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
