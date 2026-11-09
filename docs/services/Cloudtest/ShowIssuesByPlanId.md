# ShowIssuesByPlanId

查询某个测试计划下的需求列表

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`GET /v1/projects/{{project_id}}/plans/{{plan_id}}/issues`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --plan_id
    required    string    path    测试计划id，测试计划的唯一标识，长度11-34位字符
  --limit
    required    integer    query    每页显示的条目数量,最大支持200条
  --offset
    required    integer    query    起始偏移量，表示从此偏移量开始查询， offset大于等于0
```

## 请求示例

```bash
hcloud Cloudtest ShowIssuesByPlanId --cli-profile=profileName --project_id=value --plan_id=value --limit=1 --offset=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  [N].project_id
    string    项目id，项目唯一标识，固定长度32位字符
  [N].plan_id
    string    测试计划id
  [N].workitem_id
    string    工作项id
  [N].parent_issue
    string    父工作项
  [N].start_date
    string    预计开始日期
  [N].end_date
    string    预计结束日期
  [N].name
    string    工作项名称
  [N].region_id
    string    region信息
  [N].owner.id
    string    对象编号
  [N].owner.name
    string    对象名称
  [N].severity.id
    string    对象编号
  [N].severity.name
    string    对象名称
  [N].status.id
    string    对象编号
  [N].status.name
    string    对象名称
  [N].tracker.id
    string    对象编号
  [N].tracker.name
    string    对象名称
  [N].iteration.id
    string    对象编号
  [N].iteration.name
    string    对象名称
  [N].module.id
    string    对象编号
  [N].module.name
    string    对象名称
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
[
  {
    "end_date": "2021-12-11 00:00:00",
    "iteration": {
      "id": 24980197,
      "name": "迭代1"
    },
    "module": {
      "id": 440310,
      "name": "新建模块1"
    },
    "name": "工作项1",
    "owner": {
      "id": "7b90e408636344328e44bf70bbae8351",
      "name": "Tester"
    },
    "parent_issue": 4192352,
    "plan_id": "c7c2ddf2ea914164ac6ee76bf11a30ea",
    "project_id": "9b26f58ec29943f681804a6628779a23",
    "region_id": "cn-north-7",
    "severity": {
      "id": 12,
      "name": "一般"
    },
    "start_date": "2021-12-10 00:00:00",
    "status": {
      "id": 1,
      "name": "新建"
    },
    "tracker": {
      "id": 7,
      "name": "Story"
    },
    "workitem_id": 4192353
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
