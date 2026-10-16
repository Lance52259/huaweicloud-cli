# ShowHistoryDetails

获取构建历史详情信息接口

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`GET /v3/jobs/{{job_id}}/{{build_number}}/history-details`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --build_number
    required    integer    path    构建任务的构建编号，从1开始，每次构建递增1
  --job_id
    required    string    path    构建的任务ID；
    编辑构建任务时，浏览器URL末尾的32位数字、字母组合的字符串。
```

## 请求示例

```bash
hcloud CodeArtsBuild ShowHistoryDetails --cli-profile=profileName --build_number=1 --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_name
    string    构建任务名称
  build_number
    integer    构建编号
  project_id
    string    构建任务所在项目的ID
  project_name
    string    构建任务所在项目的名称
  parameters.{*}
    string    本次构建的参数，Map类型，敏感参数值返回*号
  build_steps.[N].name
    string    步骤名称
  build_steps.[N].status
    string    步骤状态,可选值（running运行中，success成功，error失败，未运行为空字符串）
  build_steps.[N].build_time
    integer    步骤执行时长，单位ms
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "build_number": 5,
  "build_steps": [
    {
      "build_time": 8366,
      "name": "代码检出",
      "status": "success"
    },
    {
      "build_time": 0,
      "name": "上传软件包到软件发布库",
      "status": ""
    }
  ],
  "job_name": "测试任务01",
  "parameters": {
    "no_static_limit_param_name": "no_static_limit_param_value_1",
    "no_static_param_name": "no_static_param_value",
    "sentive_param_name": "******",
    "static_limit_param_name": "static_limit_param_value_1",
    "static_param_name": "static_param_value"
  },
  "project_id": "6ecbc5bac7c8442fb3d2563d53c13582",
  "project_name": "test-project"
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
