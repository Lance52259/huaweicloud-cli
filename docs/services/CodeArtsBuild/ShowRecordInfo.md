# ShowRecordInfo

获取构建记录信息(待下线)

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`GET /v3/jobs/{{job_id}}/{{build_no}}/record-info`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --build_no
    required    integer    path    构建任务的构建编号，从1开始，每次构建递增1
  --job_id
    required    string    path    构建的任务ID；
    编辑构建任务时，浏览器URL末尾的32位数字、字母组合的字符串。
```

## 请求示例

```bash
hcloud CodeArtsBuild ShowRecordInfo --cli-profile=profileName --build_no=1 --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  success
    boolean    状态
  message
    string    消息
  err_code
    string    错误码
  result.id
    string    id
  result.build_project_id
    string    构建工程ID,唯一对应codeci_job_id
  result.build_record_id
    string    构建记录ID
  result.parent_record_id
    string    父构建记录ID
  result.devcloud_project_id
    string    项目ID
  result.codeci_job_id
    string    codeci任务ID,唯一对应build_project_id
  result.user_id
    string    用户ID
  result.build_no
    integer    构建编号
  result.daily_build_num
    string    每日构建编号，每日从1开始
  result.execution_id
    string    八爪鱼任务ID
  result.repo_name
    string    仓库名称
  result.repo_id
    string    仓库id
  result.branch
    string    仓库分支
  result.tag
    string    仓库tag
  result.commit
    string    仓库commit ID
  result.commit_message
    string    仓库commit提交信息
  result.commit_create_time
    string    commit创建时间
  result.trigger_type
    string    触发类型
  result.build_type
    string    构建类型
  result.status
    string    构建状态
  result.domain_id
    string    租户ID
  result.create_time
    string    任务创建时间
  result.schedule_time
    string    构建下发耗时
  result.queued_time
    string    构建排队耗时
  result.start_time
    string    开始构建时间
  result.runnable_time
    string    八爪鱼真正开始构建时间
  result.finish_time
    string    构建结束时间
  result.duration
    number    构建时长
  result.record_status
    string    record状态
  result.use_private_slave
    integer    是否使用自定义执行机
  result.region
    string    租户所在region
  result.err_msg
    string    错误信息
  result.build_config_type
    string    构建配置类型，YAML或ACTION
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "branch": "buildflow_env",
    "build_config_type": "YAML",
    "build_no": 532,
    "build_project_id": "31581e9f-5772-4053-a50c-d5690578c8fd",
    "build_record_id": "9d6169b9-022d-458c-9dc8-48cc94cc4083",
    "build_type": "branch",
    "codeci_job_id": "68491d9bc97b4774adb93e29b46d2dc6",
    "commit": null,
    "commit_create_time": "2022-10-11T08:28:42.000+00:00",
    "commit_message": null,
    "create_time": "2022-10-11T08:28:42.000+00:00",
    "daily_build_num": "20221011.29",
    "devcloud_project_id": "b4d3971c3988463b865f6f920846149e",
    "domain_id": "60021bab32fd450aa2cb89226f425e06",
    "duration": 100068,
    "err_msg": null,
    "execution_id": "j_YE1bu9Z7",
    "finish_time": "2022-10-11T08:30:27.000+00:00",
    "id": "eb9d73c7-61b3-4823-b476-a7c00c493b8a",
    "parent_record_id": null,
    "queued_time": "2022-10-11T08:28:45.000+00:00",
    "record_status": null,
    "region": "cn-north-7",
    "repo_id": "2111616838",
    "repo_name": "maven",
    "runnable_time": "2022-10-11T08:16:04.000+00:00",
    "schedule_time": "2022-10-11T08:28:45.000+00:00",
    "start_time": "2022-10-11T08:28:47.000+00:00",
    "status": "SUCCESS",
    "tag": null,
    "trigger_type": "MANUAL",
    "use_private_slave": 0,
    "user_id": "ae22fd035f354cfa8d82a3f1c8940446"
  },
  "success": true
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
