# CreateIpdProjectIssue

创建IPD项目的工作项

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`POST /v1/ipdprojectservice/projects/{{project_id}}/issues`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud ProjectMan CreateIpdProjectIssue --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan CreateIpdProjectIssue --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "assigned_cc": [
      {}
    ],
    "assignee": "eab51c9c46f84d3aab838e1db6401232",
    "business_domain": "software",
    "category": "RR",
    "category_layer_id": "10009",
    "description": "\u003cp\u003e【需求背景】\u003c/p\u003e\u003cp\u003e\u003cbr\u003e\u003c/p\u003e\u003cp\u003e【需求价值】\u003c/p\u003e\u003cp\u003e\u003cbr\u003e\u003c/p\u003e\u003cp\u003e【需求详情】\u003c/p\u003e",
    "domain_id": "884444585219948545",
    "expect_delivery_time": 1688227200000,
    "feature_set": "884444585219948545",
    "ir2feature": "984444585219948555",
    "ir2rr": "984444585219948555",
    "link": "984444585219948555",
    "need_break": "yes",
    "parent_id": "984444585219948555",
    "plan_end_date": 1688918400000,
    "plan_iteration": "884444585219948555",
    "plan_pi": "884444585219948522",
    "plan_start_date": 1688918400000,
    "priority": "低",
    "recipient": [
      {}
    ],
    "src_domain": "884444585219948545",
    "status": "Analyse",
    "submitted_by": "eab51c9c46f84d3aab838e1db6401232",
    "title": "需求管理",
    "us2rr": "984444585219948555",
    "workload_man_day": 10
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ProjectMan CreateIpdProjectIssue --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
