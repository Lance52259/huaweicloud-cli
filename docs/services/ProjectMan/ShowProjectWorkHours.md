# ShowProjectWorkHours

按用户查询工时（单项目）

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`POST /v4/projects/{{project_id}}/work-hours`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    body    每页显示数量，每页最多显示100条
  --offset
    required    integer    body    偏移量,offset是limit的整数倍，limit=10,offset=0,10,20...
  --begin_time
    optional    string    body    工时开始日期，年-月-日
  --end_time
    optional    string    body    工时结束日期，年-月-日
  --user_ids.[N]
    optional    array<string>    body    用户id
  --work_hours_dates
    optional    string    body    工时日期，以逗号分隔，年-月-日
  --work_hours_types
    optional    string    body    工时类型，以逗号分隔,21:研发设计,22:后端开发,23:前端开发(Web),24:前端开发(小程序),25:前端开发(App),26:测试验证,27:缺陷修复,28:UI设计,29:会议,30:公共事务,31:培训,32:研究,33:其它,34:调休请假
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ProjectMan ShowProjectWorkHours --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan ShowProjectWorkHours --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "begin_time": "2018-07-04",
    "end_time": "2018-07-05",
    "limit": 100,
    "offset": 1,
    "user_ids": [
      {}
    ],
    "work_hours_dates": "2020-05-02,2020-03-02,2021-09-01",
    "work_hours_types": "21，22，23"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ProjectMan ShowProjectWorkHours --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  work_hours.[N].project_name
    string    项目名称
  work_hours.[N].nick_name
    string    用户昵称
  work_hours.[N].user_id
    string    用户id
  work_hours.[N].user_name
    string    用户名
  work_hours.[N].work_date
    string    工时日期
  work_hours.[N].work_hours_num
    string    工时花费
  work_hours.[N].summary
    string    工时内容
  work_hours.[N].work_hours_type_name
    string    工时类型
  work_hours.[N].issue_id
    integer    工作项id
  work_hours.[N].issue_type
    string    工作项类型
  work_hours.[N].subject
    string    工作项标题
  work_hours.[N].created_time
    string    工作项创建时间
  work_hours.[N].closed_time
    string    工作项结束时间
  work_hours.[N].work_hours_created_time
    string    工时创建时间
  work_hours.[N].work_hours_updated_time
    string    工时更新时间
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"work_hours\": [\n    {\n      \"project_name\": \"demo\",\n      \"nick_name\": \"demo\",\n      \"user_id\": \"09d75cdd9a00d44d2f17c01875483f26\",\n      \"user_name\": \"userName\",\n      \"work_date\": \"2020-02-19\",\n      \"work_hours_num\": \"2.0\",\n      \"summary\": \"summaryXXXXX\",\n      \"work_hours_type_name\": \"后端开发\",\n      \"issue_id\": 123456,\n      \"issue_type\": \"Story\",\n      \"subject\": \"title\",\n      \"created_time\": \"2019-12-17\",\n      \"closed_time\": \"2019-12-20\",\n      \"work_hours_created_time\": \"2019-12-17 09:00:00\",\n      \"work_hours_updated_time\": \"2019-12-20 15:00:00\"\n    }\n  ],\n  \"total\": 1\n}"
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
