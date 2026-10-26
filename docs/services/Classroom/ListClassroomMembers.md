# ListClassroomMembers

根据课堂ID获取指定课堂的课堂成员列表，支持分页，搜索字段默认同时匹配姓名，学号，用户名，班级。

- 云服务：Classroom（Classroom）
- 接口版本：v3
- 请求方式：`GET /v3/classrooms/{{classroom_id}}/members`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --classroom_id
    required    string    path    课堂ID
  --filter
    optional    string    query    按照条件搜索学生，搜索字段会同时匹配姓名，学号，用户名，班级
  --limit
    optional    integer    query    每页包含的信息记录数
  --offset
    optional    integer    query    信息记录的起始编号
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Classroom ListClassroomMembers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Classroom ListClassroomMembers --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "classroom_id": "value"
  },
  "query": {
    "filter": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Classroom ListClassroomMembers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  members.[N].member_id
    string    成员ID
  members.[N].name
    string    成员名称
  members.[N].number
    string    成员学号/工号
  members.[N].class_name
    string    成员所在班级的名字
  members.[N].user_name
    string    成员用户名
  members.[N].join_time
    string    成员加入课堂时间，日期格式：yyyy-MM-dd HH:mm:ss
  members.[N].job_received_count
    integer    该成员已接收到的作业数量
  members.[N].job_finished_count
    integer    该成员已完成的作业数量
  members.[N].job_finished_rate
    number    该成员作业完成率
  total
    integer    课堂成员总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "members": [
    {
      "class_name": "Java高级编程一班",
      "job_finished_count": 0,
      "job_finished_rate": 0,
      "job_received_count": 4,
      "join_time": "2019-11-19 01:56:21",
      "member_id": "f37ad8c959c24bd880fd20296867c1ef",
      "name": "张三",
      "number": "0001",
      "user_name": "zhangsan001"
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
