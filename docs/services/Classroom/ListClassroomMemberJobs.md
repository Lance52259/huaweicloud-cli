# ListClassroomMemberJobs

查询课堂下指定成员的作业信息

- 云服务：Classroom（Classroom）
- 接口版本：v3
- 请求方式：`GET /v3/classrooms/{{classroom_id}}/jobs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --classroom_id
    required    string    path    课堂ID
  --member_id
    required    string    query    用户ID
  --limit
    optional    integer    query    每页包含的信息记录数
  --offset
    optional    integer    query    信息记录的起始编号
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Classroom ListClassroomMemberJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Classroom ListClassroomMemberJobs --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "classroom_id": "value"
  },
  "query": {
    "limit": 1,
    "member_id": "value",
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Classroom ListClassroomMemberJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  jobs.[N].name
    string    作业名称
  jobs.[N].average_score
    string    作业均分(作业有均分该字段才返回)
  jobs.[N].score
    integer    作业得分(作业有分数该字段才返回)
  jobs.[N].send_time
    string    作业下发时间, 日期格式：yyyy-MM-dd HH:mm:ss
  jobs.[N].last_submit_time
    string    作业最后一次提交时间, 日期格式：yyyy-MM-dd HH:mm:ss
  total
    integer    学生作业总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobs": [
    {
      "average_score": "99",
      "last_submit_time": "2019-12-12 12:00:00",
      "name": "作业",
      "score": 100,
      "send_time": "2019-12-12 12:00:00"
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
