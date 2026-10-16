# ShowIterationV4

查看迭代详情

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v4/iterations/{{iteration_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --iteration_id
    required    integer    path    迭代id
```

## 请求示例

```bash
hcloud ProjectMan ShowIterationV4 --cli-profile=profileName --iteration_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  begin_time
    string    迭代结束时间，年-月-日
  charts.[N].date
    string    统计时间
  charts.[N].finished_num
    integer    完成story工单
  charts.[N].iteration_id
    integer    迭代id
  charts.[N].project_num_id
    integer    项目id
  charts.[N].remaining_num
    integer    未完成story数
  charts.[N].total
    integer    总story数
  closed_total
    integer    已关闭的工单数
  created_time
    string    迭代创建时间
  end_time
    string    迭代开始时间，年-月-日
  have_task
    boolean    是否有task
  iteration_id
    integer    迭代id
  name
    string    迭代标题
  opened_total
    integer    开启的工单数
  progress
    string    工作进展
  total
    integer    工单总数
  updated_time
    string    迭代更新时间
  status
    string    迭代的状态,0 未开始，1 进行中，2 结束
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"begin_time\": \"2020-07-12\",\n  \"charts\": [\n    {\n      \"date\": \"2020-09-12\",\n      \"finished_num\": 1,\n      \"iteration_id\": 3789,\n      \"project_num_id\": 36587463,\n      \"remaining_num\": 3,\n      \"total\": 4\n    }\n  ],\n  \"closed_total\": 1,\n  \"created_time\": \"2020-06-31 09:10:03\",\n  \"end_time\": \"2020-07-19\",\n  \"have_task\": false,\n  \"iteration_id\": 35789,\n  \"name\": \"迭代1\",\n  \"opened_total\": 3,\n  \"progress\": \"25%\",\n  \"total\": 4,\n  \"updated_time\": \"2020-06-31 09:10:03\",\n  \"status\": \"0\"\n}"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.00000001",
  "error_msg": "参数错误"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
