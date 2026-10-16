# ShowBuildInfoRecord

获取任务构建记录列表

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`GET /v1/record/{{job_id}}/{{build_no}}/build-info-record`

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
hcloud CodeArtsBuild ShowBuildInfoRecord --cli-profile=profileName --build_no=1 --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.number
    integer    构建编号
  result.build_time
    integer    执行时间
  result.start_time
    integer    开始时间，时间戳
  result.job_running_status
    string    运行状态
  result.state
    string    任务状态
  result.user_id
    string    IAM用户ID
  result.executor
    string    触发构建用户
  result.nickname
    string    用户名称
  result.daily_build_number
    string    构建编号，每日从1开始
  result.trigger_type
    string    触发类型
  result.cost_time
    integer    执行时间
  result.commit_id
    string    代码提交的commit id
  result.commit_info.commit_id
    string    代码提交的commit id
  result.commit_info.created_at
    string    提交时间
  result.build_type
    string    构建类型
  result.code_branch
    string    代码仓分支
  result.scm_type
    string    代码源类型
  result.scm_web_url
    string    代码源地址
  result.commit_detail_url
    string    代码提交记录信息地址（代码源为Repo)
  error
    string    返回错误信息
  status
    string    返回状态信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": "error_message",
  "result": {
    "build_time": 0,
    "build_type": "string",
    "code_branch": "string",
    "commit_detail_url": "string",
    "commit_id": "string",
    "commit_info": {
      "commit_id": "string",
      "created_at": "string"
    },
    "cost_time": 0,
    "daily_build_number": "string",
    "executor": "string",
    "job_running_status": "string",
    "nickname": "string",
    "number": "string",
    "scm_type": "string",
    "scm_web_url": "string",
    "start_time": 0,
    "state": "string",
    "trigger_type": "string",
    "user_id": "string"
  },
  "status": "success"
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
