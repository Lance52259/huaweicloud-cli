# CreateGroupScheduledTask

创建计划任务

- 云服务：AS（AS）
- 接口版本：v1
- 请求方式：`POST /autoscaling-api/v1/{{project_id}}/scaling-groups/{{scaling_group_id}}/scheduled-tasks`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --scaling_group_id
    required    string    path    伸缩组ID
  --name
    required    string    body    计划任务名称
  --scheduled_policy.launch_time
    required    string    body    必选，执行时间，采用UTC时间，recurrence_type不填写或为空时，格式为yyyy-MM-ddTHH:mmZ, recurrence_type不为空时，格式为 HH:mm
  --instance_number.desire
    optional    integer    body    伸缩组期望实例数
  --instance_number.max
    optional    integer    body    伸缩组最大实例数
  --instance_number.min
    optional    integer    body    伸缩组最小实例数
  --scheduled_policy.end_time
    optional    string    body    仅当recurrence_type不为空时生效且必选，表示计划任务的生效结束时间，格式为yyyy-MM-ddTHH:mmZ
  --scheduled_policy.recurrence_type
    optional    string    body    非必选，不填写时计划任务为定时执行， 填写时，为周期执行，且只能填写DAILY，WEEKLY，MONTHLY 中的一种，分别为按天，按周，按月周期执行
  --scheduled_policy.recurrence_value
    optional    string    body    仅当recurrence_type为WEEKLY，MONTHLY时必选，表示周期执行的具体日期，多个日期用,分割。recurrence_type为WEEKLY时，可填入1-7， recurrence_type为MONTHLY时，可填入1-31
  --scheduled_policy.start_time
    optional    string    body    非必选，仅当recurrence_type不为空时生效，表示计划任务的生效开始时间，格式为yyyy-MM-ddTHH:mmZ，不填写时默认为任务创建成功的时间
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AS CreateGroupScheduledTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AS CreateGroupScheduledTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "instance_number": {
      "desire": 0,
      "max": 1,
      "min": 1
    },
    "name": "string",
    "scheduled_policy": {
      "end_time": "string",
      "launch_time": "string",
      "recurrence_type": "DAILY",
      "recurrence_value": "string",
      "start_time": "string"
    }
  },
  "path": {
    "project_id": "value",
    "scaling_group_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AS CreateGroupScheduledTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    计划任务ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "0h327883-324n-4dzd-9c61-68d03ee191dd"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
