# ShowBackgroundTaskProgress

查询后台任务详细信息

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/tasks/{{task_id}}/progress`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --task_id
    required    string    path    任务ID。
```

## 请求示例

```bash
hcloud DCS ShowBackgroundTaskProgress --cli-profile=profileName --project_id=value --instance_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  progress
    integer    总体进度,百分比
  remain_time
    integer    剩余时间(单位秒)
  step_details.[N].step_id
    string    任务id
  step_details.[N].step_name
    string    任务名
  step_details.[N].step_status
    string    任务状态
  step_details.[N].begin_time
    string    任务启动时间，格式为2020-06-17T07:38:42.503Z
  step_details.[N].end_time
    string    任务结束时间，格式为2020-06-17T07:38:42.503Z
  step_details.[N].error_code
    string    错误码
  step_details.[N].sub_step_details.[N].sub_step_id
    string    任务id
  step_details.[N].sub_step_details.[N].sub_step_name
    string    任务名
  step_details.[N].sub_step_details.[N].sub_step_status
    string    任务状态
  step_details.[N].sub_step_details.[N].begin_time
    string    任务启动时间，格式为2020-06-17T07:38:42.503Z
  step_details.[N].sub_step_details.[N].end_time
    string    任务结束时间，格式为2020-06-17T07:38:42.503Z
  step_details.[N].sub_step_details.[N].detail
    string    子任务的附加属性详情
  step_details.[N].sub_step_details.[N].error_code
    string    错误码
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "progress": 30,
  "remain_time": 100,
  "step_details": [
    {
      "begin_time": "2022-09-01 11:52:24",
      "end_time": "2022-09-01 11:52:29",
      "error_code": "DCS.4064",
      "step_id": "9d1d1da8-650e-406f-81e4-b3c11515869f",
      "step_name": "前置检查",
      "step_status": "FINISH",
      "sub_step_details": [
        {
          "begin_time": "2022-09-01 11:52:24",
          "detail": "",
          "end_time": "2022-09-01 11:52:26",
          "error_code": "DCS.4065",
          "sub_step_id": "4692b05b-fa55-4f7d-9be6-527bde25b424",
          "sub_step_name": "资源检查",
          "sub_step_status": "FINISH"
        },
        {
          "begin_time": "2022-09-01 11:52:26",
          "detail": "",
          "end_time": "2022-09-01 11:52:29",
          "error_code": "DCS.4064",
          "sub_step_id": "4692b05b-fa55-4f7d-9be6-527bde25b425",
          "sub_step_name": "实例状态检查",
          "sub_step_status": "FINISH"
        }
      ]
    },
    {
      "begin_time": "2022-09-01 11:52:30",
      "end_time": "2022-09-01 11:54:30",
      "error_code": "DCS.4065",
      "step_id": "9d1d1da8-650e-406f-3fad-c4a22515869f",
      "step_name": "数据迁移",
      "step_status": "EXECUTING",
      "sub_step_details": [
        {
          "begin_time": "2022-09-01 11:52:30",
          "detail": "{node_id:9996c3376318417281fb5e611f3fb1a0,slot_range:[0 5460],full_migration:迁移中,inc_migration:迁移中}",
          "end_time": "2022-09-01 11:53:30",
          "error_code": "DCS.4065",
          "sub_step_id": "cb58a8ea-b8e2-4626-b3fa-57ab1a830724",
          "sub_step_name": "申请资源",
          "sub_step_status": "FINISH"
        },
        {
          "begin_time": "2022-09-01 11:53:30",
          "detail": "{node_id:5b70f440ccc94789b34a5c98c2ba05ea,slot_range:[5461 10921],full_migration:待开始,inc_migration:待开始}",
          "end_time": "2022-09-01 11:54:30",
          "error_code": "DCS.4066",
          "sub_step_id": "f9df7fd2-b31f-4ec3-bbb1-3dc740326342",
          "sub_step_name": "申请资源",
          "sub_step_status": "FINISH"
        }
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
