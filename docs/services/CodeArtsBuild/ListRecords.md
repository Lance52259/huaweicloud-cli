# ListRecords

获取指定工程的构建记录列表

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`GET /v1/record/{{build_project_id}}/records`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --build_project_id
    required    string    path    构建工程项目ID，36位数字、小写字母组合。
  --branches
    optional    array<string>    query    需要搜索的分支列表
  --from_date
    optional    string    query    查询起止时间,格式：yyyy-MM-dd HH:mm:ss
  --limit
    optional    integer    query    每页显示的条目数量，小于等于100
  --page
    optional    integer    query    分页页码，表示从此页开始查询，大于等于0
  --tags
    optional    array<string>    query    需要搜索的标签列表
  --to_date
    optional    string    query    查询结束时间,格式：yyyy-MM-dd HH:mm:ss
  --triggers
    optional    array<string>    query    需要搜索的触发类型列表
```

## 请求示例

1. 执行 `hcloud CodeArtsBuild ListRecords --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsBuild ListRecords --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "build_project_id": "value"
  },
  "query": {
    "branches": [
      "value1"
    ],
    "from_date": "value",
    "limit": 1,
    "page": 1,
    "tags": [
      "value1"
    ],
    "to_date": "value",
    "triggers": [
      "value1"
    ]
  }
}
```

```bash
hcloud CodeArtsBuild ListRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.pagination.page
    integer    分页页数
  result.pagination.limit
    integer    每页数量
  result.pagination.total
    integer    总数
  result.data.[N].id
    string    唯一标识
  result.data.[N].status
    string    状态
  result.data.[N].status_code
    integer    状态码
  result.data.[N].create_time
    string    创建时间
  result.data.[N].schedule_time
    string    等待时间
  result.data.[N].queued_time
    string    排队时间
  result.data.[N].start_time
    string    开始时间
  result.data.[N].finish_time
    string    完成时间
  result.data.[N].duration
    integer    持续时间
  result.data.[N].build_duration
    integer    构建时间
  result.data.[N].pending_duration
    integer    等待时间
  result.data.[N].project_id
    string    工程ID
  result.data.[N].display_name
    string    子任务名称
  result.data.[N].trigger_name
    string    触发者名称
  result.data.[N].group_name
    string    分组名
  result.data.[N].execution_id
    string    八爪鱼任务ID
  result.data.[N].parameters.[N].name
    string    参数名
  result.data.[N].parameters.[N].secret
    boolean    是否为私密参数
  result.data.[N].parameters.[N].value
    string    参数值
  result.data.[N].parameters.[N].type
    string    类型
  result.data.[N].repository
    string    仓库地址
  result.data.[N].branch
    string    分支名
  result.data.[N].revision
    string    commitId
  result.data.[N].build_yml_path
    string    yaml路径
  result.data.[N].build_yml_url
    string    yaml地址
  result.data.[N].daily_build_number
    string    构建每日编号
  result.data.[N].build_record_type.rerun
    boolean    是否rerun
  result.data.[N].build_record_type.trigger_type
    string    触发类型
  result.data.[N].build_record_type.record_type
    string    记录类型
  result.data.[N].build_record_type.is_rerun
    boolean    是否返回
  result.data.[N].trigger_type
    string    触发类型
  result.data.[N].scm_type
    string    代码源类型
  result.data.[N].scm_web_url
    string    代码源地址
  result.data.[N].user_id
    string    用户id
  result.data.[N].build_no
    string    构建编码
  result.data.[N].daily_build_no
    string    构建每日编号
  result.data.[N].dev_cloud_build_type
    string    构建类型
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
    "data": [
      {
        "branch": "master",
        "build_duration": 0,
        "build_no": "2",
        "build_record_type": {
          "record_type": "JOB",
          "trigger_type": "MANUAL"
        },
        "build_yml_path": ".cloudbuild/build.yml",
        "build_yml_url": "https://codehub.devcloud.cn-north-7.ulanqab.huawei.com:6823252f543d4915b49892a5fd9f0ec3/APITestCreateMaven02/blob/master/.cloudbuild/build.yml",
        "create_time": "2024-06-26T08:25:09.000+00:00",
        "daily_build_no": "20240626.2",
        "daily_build_number": "20240626.2",
        "dev_cloud_build_type": "branch",
        "display_name": "APITest-getInfo-yCAdLM",
        "duration": 0,
        "execution_id": "j_VCcmey1D",
        "finish_time": "2024-06-26T08:25:26.000+00:00",
        "group_name": "",
        "id": "534488f1-8f08-4e2b-9bbb-9f3f20e0708e",
        "parameters": [
          {
            "name": "codeBranch",
            "secret": false,
            "value": "master"
          }
        ],
        "pending_duration": 0,
        "project_id": "a3270d84-ddc7-4288-b985-f801871b260d",
        "queued_time": "2024-06-26T08:25:09.000+00:00",
        "repository": "https://codehub.devcloud.cn-north-7.ulanqab.huawei.com:6823252f543d4915b49892a5fd9f0ec3/APITestCreateMaven02.git",
        "revision": "",
        "schedule_time": "2024-06-26T08:25:11.000+00:00",
        "scm_type": "codehub",
        "scm_web_url": "https://devcloud.cn-north-7.ulanqab.huawei.com/codehub/2111857371/home",
        "start_time": "2024-06-26T08:25:09.000+00:00",
        "status": "ABORTED",
        "status_code": 8,
        "trigger_name": "testUser",
        "trigger_type": "MANUAL",
        "user_id": "ae22fd035f354cfa8d82a3f1c8940446"
      }
    ],
    "pagination": {
      "limit": 10,
      "page": 0,
      "total": -1
    }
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
