# ListBriefRecord

获取指定工程的简要构建信息

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`POST /v1/record/brief`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    required    integer    query    每页显示的条目数量，limit小于等于100
  --[N]
    optional    array<string>    body    build_project_id，构建工程ID，36位UUID
```

## 请求示例

1. 执行 `hcloud CodeArtsBuild ListBriefRecord --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsBuild ListBriefRecord --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1
  }
}
```

```bash
hcloud CodeArtsBuild ListBriefRecord --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.[N].project_id
    string    需要查询的项目ID
  result.[N].brief_build_record_dtos.[N].id
    string    构建任务的ID
  result.[N].brief_build_record_dtos.[N].status
    string    状态
  result.[N].brief_build_record_dtos.[N].duration
    integer    构建时长
  result.[N].brief_build_record_dtos.[N].create_time
    string    创建时间
  result.[N].brief_build_record_dtos.[N].schedule_time
    string    构建下发时间
  result.[N].brief_build_record_dtos.[N].queued_time
    string    构建排队耗时
  result.[N].brief_build_record_dtos.[N].start_time
    string    开始时间
  result.[N].brief_build_record_dtos.[N].finish_time
    string    结束时间
  result.[N].brief_build_record_dtos.[N].build_duration
    integer    子任务构建耗时
  result.[N].brief_build_record_dtos.[N].pending_duration
    integer    等待时间
  result.[N].brief_build_record_dtos.[N].project_id
    string    所属的项目ID
  result.[N].brief_build_record_dtos.[N].build_no
    integer    构建任务的构建编号，从1开始，每次构建递增1
  result.[N].brief_build_record_dtos.[N].branch
    string    代码分支
  result.[N].brief_build_record_dtos.[N].revision
    string    commitId
  result.[N].brief_build_record_dtos.[N].trigger_name
    string    触发者名称
  result.[N].brief_build_record_dtos.[N].daily_build_number
    string    构建编号，每日从1开始
  error
    object    错误
  status
    string    状态信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": {},
  "result": [
    {
      "brief_build_record_dtos": [
        {
          "branch": "master",
          "build_duration": 0,
          "build_no": 227,
          "create_time": "2024-08-31 10:58:02",
          "daily_build_number": "string",
          "duration": 0,
          "finish_time": "2024-08-12T02:31:01+0800",
          "id": "bf44443d-190b-4f21-8f6c-08cf511e8415",
          "pending_duration": 0,
          "project_id": "string",
          "queued_time": "2024-08-12T02:31:01+0800",
          "revision": "e980b883c1590363818225ec649d7cf161f0d49c",
          "schedule_time": "2024-08-12T02:31:01+0800",
          "start_time": "2024-08-12T02:31:01+0800",
          "status": "SCHEDULE_FAILURE",
          "trigger_name": "devcloud_codeci_z00485259_03"
        }
      ],
      "project_id": "string"
    }
  ],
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
