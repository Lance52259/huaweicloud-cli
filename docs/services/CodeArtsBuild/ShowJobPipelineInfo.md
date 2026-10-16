# ShowJobPipelineInfo

流水线查看构建任务信息

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`GET /v1/job/{{job_id}}/pipeline-info`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --job_id
    required    string    path    构建的任务ID；
    编辑构建任务时，浏览器URL末尾的32位数字、字母组合的字符串。
  --all
    optional    string    query    输入"true"或者"false"来控制返回参数是不是完整的
  --check_param_used
    optional    string    query    移除未使用的参数
```

## 请求示例

```bash
hcloud CodeArtsBuild ShowJobPipelineInfo --cli-profile=profileName --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.scms.[N].branch
    string    代码分支
  result.scms.[N].url
    string    代码仓地址
  result.scms.[N].repo_id
    string    repo的id
  result.scms.[N].web_url
    string    代码仓http地址
  result.scms.[N].scm_type
    string    仓库类别，Repo、Github等
  result.scms.[N].is_auto_build
    boolean    是否自动构建
  result.scms.[N].enable_git_lfs
    boolean    是否启用gitlfs
  result.scms.[N].build_type
    string    构建类别
  result.scms.[N].depth
    string    克隆深度
  result.scms.[N].end_point_id
    string    endpointId
  result.scms.[N].source
    string    source
  result.scms.[N].group_name
    string    仓库分组
  result.scms.[N].repo_name
    string    仓库名称
  result.parameters.[N].region
    string    地域
  result.parameters.[N].language
    string    语言
  result.parameters.[N].name
    string    名称
  result.parameters.[N].params.[N].name
    string    参数名称
  result.parameters.[N].params.[N].value
    string    参数值
  result.job_name
    string    任务名称
  result.job_name_massage
    string    任务名称信息
  result.job_name_regex
    string    任务名称正则
  result.source_code
    string    任务名称正则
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
    "job_name": "testJobName",
    "job_name_massage": "Enter a maximum of 115 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.",
    "job_name_regex": "",
    "parameters": {
      "name": "hudson.model.StringParameterDefinition",
      "params": [
        {
          "name": "name",
          "value": "codeBranch"
        }
      ]
    },
    "scms": [
      {
        "branch": "master",
        "build_type": "branch",
        "depth": "1",
        "group_name": "b4d3971c3988463b865f6f920846149e/aaa",
        "is_auto_build": false,
        "repo_id": "2111898074",
        "repo_name": "Unit",
        "scm_type": "codehub",
        "url": "git@codehub.devcloud.cn-north-7.ulanqab.huawei.com:b4d3971c3988463b865f6f920846149e/aaa/Unit.git",
        "web_url": "https://devcloud.cn-north-7.ulanqab.huawei.com/codehub/2111898074/home"
      }
    ],
    "source_code": "codeci"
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
