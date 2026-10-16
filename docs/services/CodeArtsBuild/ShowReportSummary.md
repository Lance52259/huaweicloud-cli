# ShowReportSummary

获取覆盖率接口

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`GET /v1/report/{{job_id}}/summary`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --job_id
    required    string    path    构建的任务ID；
    编辑构建任务时，浏览器URL末尾的32位数字、字母组合的字符串。
  --build_no
    required    integer    query    构建任务的构建编号，从1开始，每次构建递增1
```

## 请求示例

```bash
hcloud CodeArtsBuild ShowReportSummary --cli-profile=profileName --job_id=value --build_no=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    状态
  error
    object    错误
  result.summary.job_id
    string    任务编号
  result.summary.build_no
    integer    构建编号
  result.summary.stage_name
    string    步骤名称，对应构建步骤，例如stage2
  result.summary.root_id
    string    报告编号
  result.summary.total
    integer    总数
  result.summary.success
    integer    成功数量
  result.summary.failures
    integer    失败数量
  result.summary.errors
    integer    错误数量
  result.summary.others
    integer    其他
  result.summary.success_density
        构建时长
  result.summary.execution_time
    integer    执行耗时
  result.summary.genrate_time
    string    生成时间
  result.summary.region
    string    局点
  result.summary.is_success
    boolean    是否通过
  result.sub_summarys.[N].job_id
    string    任务编号
  result.sub_summarys.[N].build_no
    integer    构建编号
  result.sub_summarys.[N].stage_name
    string    步骤名称，对应构建步骤，例如stage2
  result.sub_summarys.[N].root_id
    string    报告编号
  result.sub_summarys.[N].total
    integer    总数
  result.sub_summarys.[N].success
    integer    成功数量
  result.sub_summarys.[N].failures
    integer    失败数量
  result.sub_summarys.[N].errors
    integer    错误数量
  result.sub_summarys.[N].others
    integer    其他
  result.sub_summarys.[N].success_density
        构建时长
  result.sub_summarys.[N].execution_time
    integer    执行耗时
  result.sub_summarys.[N].genrate_time
    string    生成时间
  result.sub_summarys.[N].region
    string    局点
  result.sub_summarys.[N].is_success
    boolean    是否通过
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": null,
  "result": {
    "sub_summarys": [
      {
        "build_no": 1,
        "errors": 0,
        "execution_time": 8602,
        "failures": 0,
        "genrate_time": "2024-09-20T06:41:03.000+00:00",
        "is_success": true,
        "job_id": "c798139500d2456d82d95d108f182b5a",
        "others": 0,
        "region": "cn-north-7",
        "root_id": "e3dc82de-597b-46e4-98e7-7b55652184de",
        "stage_name": "stage3",
        "success": 1,
        "success_density": 1,
        "total": 1
      }
    ],
    "summary": {
      "build_no": 1,
      "errors": 0,
      "execution_time": 8602,
      "failures": 0,
      "genrate_time": "2024-09-20T06:41:03.000+00:00",
      "is_success": true,
      "job_id": "c798139500d2456d82d95d108f182b5a",
      "others": 0,
      "region": "cn-north-7",
      "root_id": "025fa618-a241-4219-87b5-e0e2b0ce0c89",
      "stage_name": "stage3",
      "success": 1,
      "success_density": 1,
      "total": 1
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
