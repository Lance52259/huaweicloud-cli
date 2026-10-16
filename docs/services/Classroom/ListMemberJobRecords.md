# ListMemberJobRecords

查询学生指定作业的习题提交记录信息(针对函数习题)

- 云服务：Classroom（Classroom）
- 接口版本：v3
- 请求方式：`GET /v3/jobs/{{job_id}}/exercises/{{exercise_id}}/records`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --exercise_id
    required    string    path    习题ID
  --job_id
    required    string    path    作业ID
  --member_id
    required    string    query    用户ID
  --limit
    optional    integer    query    每页包含的信息记录数
  --offset
    optional    integer    query    信息记录的起始编号
```

## 请求示例

1. 执行 `hcloud Classroom ListMemberJobRecords --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Classroom ListMemberJobRecords --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "exercise_id": "value",
    "job_id": "value"
  },
  "query": {
    "limit": 1,
    "member_id": "value",
    "offset": 1
  }
}
```

```bash
hcloud Classroom ListMemberJobRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  records.[N].name
    string    第XX次提交
  records.[N].auto_score
    integer    习题判题得分
  records.[N].case_pass_count
    integer    习题用例通过数
  records.[N].exe_case_count
    integer    习题用例总数
  records.[N].code_line
    integer    代码行数
  records.[N].commit_time
    string    习题提交时间, 日期格式：yyyy-MM-dd HH:mm:ss
  records.[N].complexity_file_avg
    string    习题圈复杂度
  records.[N].auto_score_using_time
    integer    习题判题耗时(毫秒)
  total
    integer    习题提交总次数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "records": [
    {
      "auto_score": 90,
      "auto_score_using_time": 2000,
      "case_pass_count": 10,
      "code_line": 120,
      "commit_time": "2019-12-12 12:00:00",
      "complexity_file_avg": "2.0",
      "exe_case_count": 5,
      "name": "第3次提交"
    }
  ],
  "total": 1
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
