# SearchIssues

高级查询我的待办工作项

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`POST /v4/issues`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --author_id
    optional    string    body    工作项创建人id
  --closed_on
    optional    string    body    工作项结束时间区间
  --created_on
    optional    string    body    工作项创建时间区间
  --developer_id
    optional    string    body    工作项开发人员id
  --due_date
    optional    string    body    工作项预计结束日期区间
  --limit
    optional    integer    body    每页显示数量
  --offset
    optional    integer    body    偏移量,offset是limit的整数倍，limit=10,offset=0,10,20...
  --priority_id
    optional    string    body    工作项优先级id
  --start_date
    optional    string    body    工作项预计开始日期区间
  --status_id
    optional    string    body    工作项状态
  --subject
    optional    string    body    搜索关键词
  --tracker_id
    optional    string    body    工作项类型
  --updated_on
    optional    string    body    工作项更新时间区间
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ProjectMan SearchIssues --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan SearchIssues --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "author_id": "4079,4090",
    "closed_on": "1680278400000,1682783999000",
    "created_on": "1680278400000,1682783999000",
    "developer_id": "4079,4090",
    "due_date": "1680278400000,1682956799000",
    "limit": 10,
    "offset": 10,
    "priority_id": "2,3",
    "start_date": "1680278400000,1682006399000",
    "status_id": "5",
    "subject": "用户",
    "tracker_id": "5,6,7,3,2",
    "updated_on": "1680278400000,1682783999000"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ProjectMan SearchIssues --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  issue_list.[N].id
    integer    工作项id
  issue_list.[N].subject
    string    工作项标题
  issue_list.[N].parent_issue_id
    integer    父工作项id
  issue_list.[N].parent_issue.id
    integer    父工作项id
  issue_list.[N].parent_issue.subject
    string    父工作项标题
  issue_list.[N].project.id
    integer    项目id
  issue_list.[N].project.identifier
    string    项目uuid
  issue_list.[N].project.name
    string    项目名称
  issue_list.[N].project.type
    string    项目类型
  issue_list.[N].release_dev
    string    发布版本
  issue_list.[N].find_release_dev
    string    发现发布版本
  issue_list.[N].done_ratio
    integer    工作项完成度
  issue_list.[N].expected_work_hours
    number    预计工时
  issue_list.[N].actual_work_hours
    number    实际工时
  issue_list.[N].tracker.id
    integer    工作项类型id
  issue_list.[N].tracker.name
    string    工作项类型名称
  issue_list.[N].order.id
    integer    优先级顺序id
  issue_list.[N].order.name
    string    优先级顺序名称
  issue_list.[N].severity.id
    integer    重要程度id
  issue_list.[N].severity.name
    string    重要程度名称
  issue_list.[N].priority.id
    integer    工作项优先级id
  issue_list.[N].priority.name
    string    工作项优先级名称
  issue_list.[N].domain.id
    integer    领域id
  issue_list.[N].domain.name
    string    领域名称
  issue_list.[N].position
    number    排序数值
  issue_list.[N].module.id
    integer    模块id
  issue_list.[N].module.name
    string    模块名称
  issue_list.[N].module.path_name
    string    模块路径名称
  issue_list.[N].assigned_to.id
    integer    用户id
  issue_list.[N].assigned_to.identifier
    string    用户uuid
  issue_list.[N].assigned_to.name
    string    用户名称
  issue_list.[N].author.id
    integer    用户id
  issue_list.[N].author.identifier
    string    用户uuid
  issue_list.[N].author.name
    string    用户名称
  issue_list.[N].developer.id
    integer    用户id
  issue_list.[N].developer.identifier
    string    用户uuid
  issue_list.[N].developer.name
    string    用户名称
  issue_list.[N].closeder.id
    integer    用户id
  issue_list.[N].closeder.identifier
    string    用户uuid
  issue_list.[N].closeder.name
    string    用户名称
  issue_list.[N].status.id
    integer    工作项状态id
  issue_list.[N].status.name
    string    工作项优先级名称
  issue_list.[N].deleted
    boolean    是否删除工作项
  issue_list.[N].is_watcher
    boolean    是否关注工作项
  issue_list.[N].closed_flag
    integer    关闭标志
  issue_list.[N].created_on
    string    工作项新建时间戳
  issue_list.[N].updated_on
    string    工作项更新时间戳
  issue_list.[N].due_date
    string    工作项预计结束时间戳
  total
    integer    工作项总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"issue_list\": [\n      {\n          \"id\": 7220820,\n          \"subject\": \"aaa\",\n          \"project\": {\n              \"name\": \"Scrum-ljx-0320\",\n              \"id\": 30387805,\n              \"identifier\": \"\",\n              \"type\": \"scrum\"\n          },\n          \"done_ratio\": 0,\n          \"expected_work_hours\": 0.0,\n          \"actual_work_hours\": 0.0,\n          \"tracker\": {\n              \"id\": 7,\n              \"name\": \"Story\"\n          },\n          \"order\": {\n              \"id\": 1,\n              \"name\": \"1.0\"\n          },\n          \"severity\": {\n              \"id\": 12,\n              \"name\": \"一般\"\n          },\n          \"priority\": {\n              \"id\": 2,\n              \"name\": \"中\"\n          },\n          \"domain\": {},\n          \"position\": 7220820.0,\n          \"module\": {},\n          \"assigned_to\": {\n              \"id\": 4091,\n              \"name\": \"\"\n          },\n          \"author\": {\n              \"id\": 4091,\n              \"name\": \"\"\n          },\n          \"developer\": {},\n          \"closeder\": {},\n          \"status\": {\n              \"id\": 1,\n              \"name\": \"新建\"\n          },\n          \"is_watcher\": false,\n          \"closed_flag\": 0,\n          \"deleted\": false,\n          \"created_on\": \"1681783846000\",\n          \"updated_on\": \"1681783846000\",\n          \"due_date\": \"1684252800000\"\n      }\n  ],\n  \"total\": 1\n}"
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
