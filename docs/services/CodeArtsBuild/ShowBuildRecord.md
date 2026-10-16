# ShowBuildRecord

查询指定构建记录详情

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`GET /v1/record/{{record_id}}/info`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --record_id
    required    string    path    记录ID,36位数字、小写字母、'-'组组合。
```

## 请求示例

```bash
hcloud CodeArtsBuild ShowBuildRecord --cli-profile=profileName --record_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.id
    string    唯一标识
  result.status
    string    状态
  result.status_code
    integer    状态码
  result.create_time
    string    创建时间
  result.schedule_time
    string    等待时间
  result.queued_time
    string    排队时间
  result.start_time
    string    开始时间
  result.finish_time
    string    完成时间
  result.duration
    integer    持续时间
  result.build_duration
    integer    构建时间
  result.pending_duration
    integer    等待时间
  result.project_id
    string    工程ID
  result.display_name
    string    子任务名称
  result.trigger_name
    string    触发者名称
  result.group_name
    string    分组名
  result.execution_id
    string    八爪鱼任务ID
  result.parameters.[N].name
    string    参数名
  result.parameters.[N].secret
    boolean    是否为私密参数
  result.parameters.[N].value
    string    参数值
  result.parameters.[N].type
    string    类型
  result.repository
    string    仓库地址
  result.branch
    string    分支名
  result.revision
    string    commitId
  result.build_yml_path
    string    yaml路径
  result.build_yml_url
    string    yaml地址
  result.daily_build_number
    string    构建每日编号
  result.build_record_type.rerun
    boolean    是否rerun
  result.build_record_type.trigger_type
    string    触发类型
  result.build_record_type.record_type
    string    记录类型
  result.build_record_type.is_rerun
    boolean    是否返回
  result.trigger_type
    string    触发类型
  result.scm_type
    string    代码源类型
  result.scm_web_url
    string    代码源地址
  result.user_id
    string    用户id
  result.build_no
    string    构建编码
  result.daily_build_no
    string    构建每日编号
  result.dev_cloud_build_type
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
    "branch": "master",
    "build_duration": 23183,
    "build_no": "6463",
    "build_record_type": {
      "is_rerun": false,
      "record_type": "JOB",
      "rerun": false,
      "trigger_type": "MANUAL"
    },
    "build_yml_path": ".cloudbuild/build.yml",
    "build_yml_url": "https://codehub.devcloud.cn-north-7.ulanqab.huawei.com:CodeCIEdgejkcsxm00001/APITest-maven/blob/e980b883c1590363818225ec649d7cf161f0d49c/.cloudbuild/build.yml",
    "create_time": "2024-06-29T08:56:18.000+00:00",
    "daily_build_no": "20240629.8",
    "daily_build_number": "20240629.8",
    "display_name": "APITest-maven",
    "duration": 26183,
    "execution_id": "j_RY0zZT3L",
    "finish_time": "2024-06-29T08:56:46.000+00:00",
    "group_name": "",
    "id": "41f0e24d-d435-4f80-88cd-19dba310f845",
    "parameters": [
      {
        "name": "codeBranch",
        "secret": false,
        "type": "string",
        "value": "master"
      }
    ],
    "pending_duration": 3000,
    "project_id": "260380a1-5773-44e5-9122-8e4b3aa63fe8",
    "queued_time": "2024-06-29T08:56:20.000+00:00",
    "repository": "https://codehub.devcloud.cn-north-7.ulanqab.huawei.com:CodeCIEdgejkcsxm00001/APITest-maven.git",
    "revision": "e980b883c1590363818225ec649d7cf161f0d49c",
    "schedule_time": "2024-06-29T08:56:19.000+00:00",
    "scm_type": "codehub",
    "scm_web_url": "https://devcloud.cn-north-7.ulanqab.huawei.com/codehub/2111859403/home",
    "start_time": "2024-06-29T08:56:23.000+00:00",
    "status": "SUCCESS",
    "status_code": 5,
    "trigger_name": "testUser",
    "trigger_type": "MANUAL",
    "user_id": "ae22fd035f354cfa8d82a3f1c8940446"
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
