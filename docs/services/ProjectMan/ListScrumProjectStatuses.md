# ListScrumProjectStatuses

查询项目的状态列表

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v4/projects/{{project_id}}/statuses`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    一次返回的数据,最小1,最大100
  --offset
    optional    integer    query    查询偏移量
  --tracker_id
    optional    integer    query    自定义字段支持的工作项类型 2任务/Task,3缺陷/Bug,5Epic,6Feature,7Story
```

## 请求示例

```bash
hcloud ProjectMan ListScrumProjectStatuses --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    状态总数
  issue_statuses.[N].id
    string    状态uuid
  issue_statuses.[N].status_id
    integer    状态数字id
  issue_statuses.[N].name
    string    状态名称
  issue_statuses.[N].tracker_ids.[N]
    array<integer>    自定义字段支持的工作项类型 2任务/Task,3缺陷/Bug,5Epic,6Feature,7Story
  issue_statuses.[N].status_attribute.id
    integer    状态属性id
  issue_statuses.[N].status_attribute.name
    string    状态属性名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"total\": 1,\n  \"issue_statuses\": [\n    {\n      \"id\": \"123cefde62004de2b62b5e8dd2c2b3af\",\n      \"status_id\": 1,\n      \"name\": \"新建\",\n      \"tracker_ids\": [\n        0\n      ],\n      \"status_attribute\": {\n        \"id\": 1,\n        \"name\": \"string\"\n      }\n    }\n  ]\n}"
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
