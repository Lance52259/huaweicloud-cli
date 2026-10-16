# CreateIpdProjectIssue

创建IPD项目的工作项

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`POST /v1/ipdprojectservice/projects/{{project_id}}/issues`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --assigned_cc.[N]
    optional    array<string>    body    抄送人id
  --assignee
    optional    string    body    责任人
  --business_domain
    optional    string    body    领域
  --category
    optional    string    body    工作项分类：[Epic,FE,IR,RR,SR,US,AR,Bug,Task]
  --category_layer_id
    optional    string    body    工作项层级ID
  --description
    optional    string    body    描述信息
  --domain_id
    optional    string    body    归属项目domainId
  --expect_delivery_time
    optional    integer    body    期望完成时间
  --feature_set
    optional    string    body    所属特性集，适用于SF类型工作项
  --ir2feature
    optional    string    body    IR关联的SF的ID
  --ir2rr
    optional    string    body    IR关联的RR的ID
  --link
    optional    string    body    关联工作项ID，多值使用英文逗号分隔
  --need_break
    optional    string    body    是否需要分解
  --parent_id
    optional    string    body    父工作项ID
  --plan_end_date
    optional    integer    body    计划结束时间
  --plan_iteration
    optional    string    body    迭代ID
  --plan_pi
    optional    string    body    PI ID
  --plan_start_date
    optional    integer    body    计划开始时间
  --priority
    optional    string    body    优先级
  --recipient.[N]
    optional    array<string>    body    承接人id
  --src_domain
    optional    string    body    提出项目domainId
  --status
    optional    string    body    状态["Committed", "Analyse", "ToBeConfirmed", "Plan", "Doing", "Delivered", "Checking"]
  --submitted_by
    optional    string    body    提交人Id
  --title
    optional    string    body    工作项名称
  --us2rr
    optional    string    body    US关联的RR的ID
  --workload_man_day
    optional    integer    body    计划工时
```

## 请求示例

1. 执行 `hcloud ProjectMan CreateIpdProjectIssue --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan CreateIpdProjectIssue --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "assigned_cc": [
      {}
    ],
    "assignee": "value",
    "business_domain": "value",
    "category": "value",
    "category_layer_id": "value",
    "description": "value",
    "domain_id": "value",
    "expect_delivery_time": 1,
    "feature_set": "value",
    "ir2feature": "value",
    "ir2rr": "value",
    "link": "value",
    "need_break": "value",
    "parent_id": "value",
    "plan_end_date": 1,
    "plan_iteration": "value",
    "plan_pi": "value",
    "plan_start_date": 1,
    "priority": "value",
    "recipient": [
      {}
    ],
    "src_domain": "value",
    "status": "value",
    "submitted_by": "value",
    "title": "value",
    "us2rr": "value",
    "workload_man_day": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ProjectMan CreateIpdProjectIssue --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  message
    string    返回信息
  result.[N]
    array<object>    返回对象列表
  status
    string    返回状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n    \"status\": \"success\",\n    \"message\": null,\n    \"result\": [\n        {\n            \"id\": \"884089331122221057\",\n            \"assignee\": \"a360371833bf4c558f796fd707b44daf\",\n            \"category\": \"RR\",\n            \"created_by\": \"a360371833bf4c558f796fd707b44daf\",\n            \"status\": \"Analyse\"\n        }\n    ]\n}"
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
