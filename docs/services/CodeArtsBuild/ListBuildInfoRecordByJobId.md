# ListBuildInfoRecordByJobId

获取任务构建记录列表v1

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`GET /v1/record/{{job_id}}/list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --job_id
    required    string    path    构建的任务ID；
    编辑构建任务时，浏览器URL末尾的32位数字、字母组合的字符串。
  --end_time
    required    string    query    区间结束时间，格式yyyy-MM-dd HH:mm:ss。
  --start_time
    required    string    query    区间开始时间，格式yyyy-MM-dd HH:mm:ss。
  --page_index
    optional    integer    query    分页页码，表示从此页开始查询， page_index大于等于0
  --page_size
    optional    integer    query    每页显示的条目数量，page_size小于等于100
```

## 请求示例

1. 执行 `hcloud CodeArtsBuild ListBuildInfoRecordByJobId --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsBuild ListBuildInfoRecordByJobId --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "job_id": "value"
  },
  "query": {
    "end_time": "value",
    "page_index": 1,
    "page_size": 1,
    "start_time": "value"
  }
}
```

```bash
hcloud CodeArtsBuild ListBuildInfoRecordByJobId --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.health_score
    string    健康度
  result.page_index
    string    分页页数
  result.total_page
    string    总页数
  result.total_record
    string    总条数
  result.job_build_states.[N].number
    integer    构建编号
  result.job_build_states.[N].build_time
    integer    执行时间
  result.job_build_states.[N].start_time
    integer    开始时间，时间戳
  result.job_build_states.[N].job_running_status
    string    运行状态
  result.job_build_states.[N].state
    string    任务状态
  result.job_build_states.[N].user_id
    string    IAM用户ID
  result.job_build_states.[N].executor
    string    触发构建用户
  result.job_build_states.[N].nickname
    string    用户名称
  result.job_build_states.[N].daily_build_number
    string    构建编号，每日从1开始
  result.job_build_states.[N].trigger_type
    string    触发类型
  result.job_build_states.[N].cost_time
    integer    执行时间
  result.job_build_states.[N].commit_id
    string    代码提交的commit id
  result.job_build_states.[N].commit_info.commit_id
    string    代码提交的commit id
  result.job_build_states.[N].commit_info.created_at
    string    提交时间
  result.job_build_states.[N].build_type
    string    构建类型
  result.job_build_states.[N].code_branch
    string    代码仓分支
  result.job_build_states.[N].scm_type
    string    代码源类型
  result.job_build_states.[N].scm_web_url
    string    代码源地址
  result.job_build_states.[N].commit_detail_url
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
  "error": null,
  "result": {
    "health_score": "0",
    "job_build_states": [
      {
        "build_time": 3525000,
        "build_type": "branch",
        "code_branch": "master",
        "commit_detail_url": "https://test.huawei.com/codehub/2111750206/ffe2ee8b44a0b2683df86b44f8ec27d71baeae86/commitdetail",
        "commit_id": "ffe2ee8b44a0b2683df86b44f8ec27d71baeae86",
        "commit_info": {
          "commit_id": "ffe2ee8b44a0b2683df86b44f8ec27d71baeae86",
          "created_at": "2023-11-21T01:48:21.000+00:00"
        },
        "cost_time": 3525000,
        "daily_build_number": "20231226.1",
        "executor": "test",
        "job_running_status": "Finished",
        "nickname": "021",
        "number": 44,
        "scm_type": "codehub",
        "scm_web_url": "https://test.huawei.com/codehub/2111750206/home",
        "start_time": 1703554641000,
        "state": "SUCCESS",
        "trigger_type": "Manual",
        "user_id": "ae22fd035f354cfa8d82a3f1c8940446"
      }
    ],
    "page_index": "0",
    "total_page": "44",
    "total_record": "44"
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
