# ShowClassroomDetail

根据课堂ID获取指定课堂的详细信息

- 云服务：Classroom（Classroom）
- 接口版本：v3
- 请求方式：`GET /v3/classrooms/{{classroom_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --classroom_id
    required    string    path    课堂ID
```

## 请求示例

```bash
hcloud Classroom ShowClassroomDetail --cli-profile=profileName --classroom_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    课堂名称
  description
    string    课堂描述
  announcement
    string    课堂公告
  announcement_time
    string    课堂公告创建时间，日期格式：yyyy-MM-dd
  create_time
    string    课堂创建时间，日期格式：yyyy-MM-dd HH:mm:ss
  update_time
    string    课堂最新更新时间，日期格式：yyyy-MM-dd HH:mm:ss
  teacher
    string    当前课堂的授课人
  credit
    number    课堂学分
  start_time
    string    课堂开始时间，日期格式：yyyy-MM-dd HH:mm:ss
  end_time
    string    课堂结束时间，日期格式：yyyy-MM-dd HH:mm:ss
  role
    string    当前用户在课堂下角色，取值范围：teacher：老师，student：学生
  school
    string    授课学校
  content_count
    integer    课堂下目录数量
  courseware_count
    integer    课堂下课件数量
  job_count
    integer    课堂下作业数量
  member_count
    integer    课堂下成员数量
  status
    string    课堂当前的状态，normal：课堂处于正常状态，archive：课堂已归档
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "announcement": "这是一个公告",
  "announcement_time": "2019-11-19",
  "content_count": 1,
  "courseware_count": 1,
  "create_time": "2019-11-19 01:56:21",
  "credit": 1.5,
  "description": "这是第一个课堂",
  "end_time": "2019-11-20 00:00:00",
  "job_count": 1,
  "member_count": 10,
  "name": "Java高级编程",
  "role": "teacher",
  "school": "华为云",
  "start_time": "2019-11-19 00:00:00",
  "status": "normal",
  "teacher": "张三",
  "update_time": "2019-11-19 01:56:21"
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
