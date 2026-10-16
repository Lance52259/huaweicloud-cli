# ShowJobDetail

根据作业ID，查询指定作业的信息

- 云服务：Classroom（Classroom）
- 接口版本：v3
- 请求方式：`GET /v3/jobs/{{job_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --job_id
    required    string    path    作业ID
```

## 请求示例

```bash
hcloud Classroom ShowJobDetail --cli-profile=profileName --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  accept_job_num
    integer    作业下发人数
  end_time
    string    作业截止时间, 日期格式：yyyy-MM-dd HH:mm:ss
  is_answer_visibility
    string    作业答案是否公布(unpublish:表示未公布答案, publish:表示已公布答案)
  is_score_visibility
    string    作业成绩是否公布(unpublish:表示未公布成绩, publish:表示已公布成绩)
  average_score
    string    作业均分
  score_job_num
    integer    老师手动评分人数
  submit_job_num
    integer    作业提交人数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "accept_job_num": 10,
  "average_score": "99",
  "end_time": "2019-11-19 01:56:21",
  "is_answer_visibility": "unpublish",
  "is_score_visibility": "unpublish",
  "score_job_num": 9,
  "submit_job_num": 10
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CM.0003",
  "error_msg": "请求参数有误"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CM.0001",
  "error_msg": "请求被拒绝访问"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "CM.0000",
  "error_msg": "服务内部错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
