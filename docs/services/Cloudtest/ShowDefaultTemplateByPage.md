# ShowDefaultTemplateByPage

获取默认模板V2

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/templates/templates-default`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --params.name
    optional    string    body    脑图模板名称
```

## 请求示例

```bash
hcloud Cloudtest ShowDefaultTemplateByPage --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    错误码
  data.total
    integer    总条数
  data.list.[N].create_time
    string    创建时间
  data.list.[N].creator_name
    string    创建人名称
  data.list.[N].creator_num
    string    创建人工号
  data.list.[N].description
    string    描述
  data.list.[N].id
    string    id 主键
  data.list.[N].is_default
    string    是否默认
  data.list.[N].mindmap
    string    脑图json
  data.list.[N].name
    string    名称
  data.list.[N].update_time
    string    更新时间
  data.limit
    integer    每页显示的条目数量，最大支持200条
  data.offset
    integer    起始偏移量，表示从此偏移量开始查询，offset大于等于0，小于等于100000
  data.pages
    integer    总页数
  data.size
    integer    每页条数
  message
    string    错误信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"code\": \"success\",\n  \"data\": {\n    \"total\": 7,\n    \"list\": [\n      {\n        \"id\": \"0793da086cbc458abca3c0b4c458ad3e\",\n        \"app\": null,\n        \"description\": \"针对于大型需求进行的测试设计，基于用户视角，进行深巷、深夜、超模、漏测等场景分析，最终确定测试范围。\",\n        \"mindmap\": \"{\\\"root\\\":{\\\"layout\\\":\\\"map\\\",\\\"shape\\\"...}\",\n        \"name\": \"E2E场景测试设计模板\",\n        \"is_default\": 1,\n        \"use_times\": null,\n        \"product_name\": null,\n        \"product_id\": null,\n        \"create_time\": null,\n        \"creator_name\": null,\n        \"creator_num\": null,\n        \"update_time\": null,\n        \"project_id\": null\n      },\n      {\n        \"id\": \"325acd9e5e8348309f4bb90ef0fdcdba\",\n        \"app\": null,\n        \"description\": \"针对于小型需求进行的测试设计，通过可靠性、安全性、可服务性、兼容性等测试分析，最终确定测试范围。\",\n        \"mindmap\": \"{\\\"root\\\":{\\\"layout\\\":\\\"map\\\",\\\"shape\\\"...}\",\n        \"name\": \"集成测试设计模板\",\n        \"is_default\": 1,\n        \"use_times\": null,\n        \"product_name\": null,\n        \"product_id\": null,\n        \"create_time\": null,\n        \"creator_name\": null,\n        \"creator_num\": null,\n        \"update_time\": null,\n        \"project_id\": null\n      },\n      {\n        \"id\": \"1ffe354de4854bfb80cf3db32db57777\",\n        \"app\": null,\n        \"description\": \"针对单个接口的测试设计，包括被测功能分析、测试资源准备、测试参数设计、接口Mock测试分析等，对于接口变更进行持续增量设计。\",\n        \"mindmap\": \"{\\\"root\\\":{\\\"layout\\\":\\\"map\\\",\\\"shape\\\"...}\",\n        \"name\": \"接口测试设计模板\",\n        \"is_default\": 1,\n        \"use_times\": null,\n        \"product_name\": null,\n        \"product_id\": null,\n        \"create_time\": null,\n        \"creator_name\": null,\n        \"creator_num\": null,\n        \"update_time\": null,\n        \"project_id\": null\n      },\n      {\n        \"id\": \"173ad359bc5240f587766324a8aa719c\",\n        \"app\": null,\n        \"description\": \"针对性能专项测试的测试设计，通过全链路全场景性能压力模型设计、压力并发策略设计、关键性能KPI监控指标分层设计等，确定测试范围及方法。\",\n        \"mindmap\": \"{\\\"root\\\":{\\\"id\\\":\\\"173ad359bc5240f587766324a8aa719c\\\"...}\",\n        \"name\": \"性能测试设计模板\",\n        \"is_default\": 1,\n        \"use_times\": null,\n        \"product_name\": null,\n        \"product_id\": null,\n        \"create_time\": null,\n        \"creator_name\": null,\n        \"creator_num\": null,\n        \"update_time\": null,\n        \"project_id\": null\n      },\n      {\n        \"id\": \"5956af5b7916495ca2b31b04bf8e1a08\",\n        \"app\": null,\n        \"description\": \"针对安全隐私专项测试的测试设计，包括通用安全测试、白盒安全验证、安全红线测试、白灰黑Fuzz测试、安全隐私功能测试、外规安全认证等安全领域分析。\",\n        \"mindmap\": \"{\\\"root\\\":{\\\"layout\\\":\\\"map\\\",\\\"shape\\\"...}\",\n        \"name\": \"安全隐私测试设计模板\",\n        \"is_default\": 1,\n        \"use_times\": null,\n        \"product_name\": null,\n        \"product_id\": null,\n        \"create_time\": null,\n        \"creator_name\": null,\n        \"creator_num\": null,\n        \"update_time\": null,\n        \"project_id\": null\n      },\n      {\n        \"id\": \"6e74117128e94cb5b74c92e087287f2b\",\n        \"app\": null,\n        \"description\": \"针对可靠性测试的测试设计，对典型的测试对象进行中间件故障、数据库故障、业务系统级故障等测试模式的分析，关注故障检测和恢复。\",\n        \"mindmap\": \"{\\\"root\\\":{\\\"layout\\\":\\\"map\\\",\\\"shape\\\"...}\",\n        \"name\": \"可靠性测试设计\",\n        \"is_default\": 1,\n        \"use_times\": null,\n        \"product_name\": null,\n        \"product_id\": null,\n        \"create_time\": null,\n        \"creator_name\": null,\n        \"creator_num\": null,\n        \"update_time\": null,\n        \"project_id\": null\n      },\n      {\n        \"id\": \"7e06e947328a45f98d50d9b987597c00\",\n        \"app\": null,\n        \"description\": \"针对于App应用进行的测试设计，关注多终端测试、手机Monkey测试、OS兼容性测试等移动端核心测试能力。\",\n        \"mindmap\": \"{\\\"root\\\":{\\\"layout\\\":\\\"map\\\",\\\"shape\\\"...}\",\n        \"name\": \"App测试策略模板\",\n        \"is_default\": 1,\n        \"use_times\": null,\n        \"product_name\": null,\n        \"product_id\": null,\n        \"create_time\": null,\n        \"creator_name\": null,\n        \"creator_num\": null,\n        \"update_time\": null,\n        \"project_id\": null\n      }\n    ],\n    \"offset\": 0,\n    \"limit\": 0,\n    \"pages\": 0,\n    \"size\": 7\n  },\n  \"message\": null\n}"
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "string",
  "data": {},
  "message": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "code": "string",
  "data": {},
  "message": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "code": "string",
  "data": {},
  "message": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "code": "string",
  "data": {},
  "message": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
