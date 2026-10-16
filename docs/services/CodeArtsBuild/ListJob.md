# ListJob

查看用户全部的构建任务列表

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`GET /v1/job/list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --build_status
    optional    string    query    构建状态
  --creator_id
    optional    string    query    创建人
  --page_index
    optional    integer    query    分页页码，表示从此页开始查询，page_index大于等于0
  --page_size
    optional    integer    query    每页显示的条目数量，page_size小于等于100
  --search
    optional    string    query    查询关键字
  --sort_field
    optional    string    query    排序字段
  --sort_order
    optional    string    query    排序方式（ASC|DESC）
```

## 请求示例

1. 执行 `hcloud CodeArtsBuild ListJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsBuild ListJob --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "build_status": "value",
    "creator_id": "value",
    "page_index": 1,
    "page_size": 1,
    "search": "value",
    "sort_field": "value",
    "sort_order": "value"
  }
}
```

```bash
hcloud CodeArtsBuild ListJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.total
    integer    任务总数
  result.job_list.[N].id
    string    任务ID
  result.job_list.[N].job_name
    string    任务名称
  result.job_list.[N].job_creator
    string    任务创建者
  result.job_list.[N].user_id
    string    用户id
  result.job_list.[N].user_name
    string    用户名
  result.job_list.[N].nick_name
    string    用户昵称
  result.job_list.[N].project_id
    string    构建任务所在项目的ID
  result.job_list.[N].project_name
    string    构建任务所在项目的名称
  result.job_list.[N].last_build_time
    number    最新执行时间
  result.job_list.[N].health_score
    integer    健康分值
  result.job_list.[N].source_code
    string    代码来源
  result.job_list.[N].last_build_status
    string    最新构建状态
  result.job_list.[N].last_job_running_status
    string    最新运行状态
  result.job_list.[N].last_build_user
    string    执行用户
  result.job_list.[N].last_build_user_id
    string    执行用户ID
  result.job_list.[N].is_finished
    boolean    是否已结束
  result.job_list.[N].disabled
    boolean    是否已禁用
  result.job_list.[N].favorite
    boolean    是否已收藏
  result.job_list.[N].is_modify
    boolean    是否有修改任务权限
  result.job_list.[N].is_delete
    boolean    是否有删除任务权限
  result.job_list.[N].is_view
    boolean    是否有查看任务权限
  result.job_list.[N].is_execute
    boolean    是否有执行任务权限
  result.job_list.[N].is_copy
    boolean    是否有复制任务权限
  result.job_list.[N].is_forbidden
    boolean    是否有禁用任务权限
  result.job_list.[N].task_id
    string    任务记录编号
  result.job_list.[N].code_branch
    string    代码分支
  result.job_list.[N].commit_id
    string    代码提交ID
  result.job_list.[N].trigger_type
    string    触发类型
  result.job_list.[N].build_time
    number    执行时间
  result.job_list.[N].scm_web_url
    string    代码源地址
  result.job_list.[N].scm_type
    string    仓库类别，Repo、Github等
  result.job_list.[N].repo_id
    string    repo的id
  result.job_list.[N].commit_detail_url
    string    代码提交记录信息地址（代码源为Repo)
  result.job_list.[N].build_number
    string    构建编号
  result.job_list.[N].forbidden_msg
    string    禁用消息
  result.job_list.[N].build_project_id
    string    构建工程ID,唯一对应codeci_job_id
  result.job_list.[N].build_type
    string    构建类别
  result.job_list.[N].tag
    string    仓库tag
  result.job_list.[N].project_permission_switch
    boolean    使用项目权限
  status
    string    返回状态信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "job_list": [
      {
        "build_number": "1",
        "build_project_id": "8597a528-068e-4bfa-a812-3c625060c007",
        "build_time": 0,
        "commit_detail_url": "",
        "commit_id": "",
        "disabled": false,
        "favorite": false,
        "forbidden_msg": "",
        "health_score": 0,
        "id": "8f4fb54a55c744beb8967cf50d96d87b",
        "is_copy": true,
        "is_delete": true,
        "is_execute": true,
        "is_finished": true,
        "is_forbidden": true,
        "is_modify": true,
        "is_view": true,
        "job_creator": "ae22fd035f354cfa8d82a3f1c8940446",
        "job_name": "APITest-JobList-running-2kDRoU",
        "last_build_status": "aborted",
        "last_build_time": 1727041445000,
        "last_build_user": "testUser",
        "last_build_user_id": "ae22fd035f354cfa8d82a3f1c8940446",
        "last_job_running_status": "Finished",
        "project_id": "6823252f543d4915b49892a5fd9f0ec3",
        "project_name": "CodeCIServer—API测试01",
        "project_permission_switch": false,
        "repo_id": "",
        "scm_type": "codehub",
        "source_code": "codeci",
        "task_id": "#20240923.1",
        "trigger_type": "Manual",
        "user_id": "ae22fd035f354cfa8d82a3f1c8940446",
        "user_name": "testUser"
      }
    ],
    "total": 20697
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
