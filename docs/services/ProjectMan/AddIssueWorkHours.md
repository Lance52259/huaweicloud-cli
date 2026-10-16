# AddIssueWorkHours

添加指定工作项工时

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`POST /v4/projects/{{project_id}}/issues/{{issue_id}}/work-hours`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --issue_id
    required    integer    path    工作项id
  --due_date
    required    string    body    工时结束日期，年-月-日
  --start_date
    required    string    body    工时开始日期，年-月-日
  --work_hours
    required    number    body    工时总数（若工时日期范围包含多天，单日工时将设为“工时总数/天数”）
  --work_hours_type_id
    optional    integer    body    工时类型id（项目预设工时类型id及名称对照：21:研发设计，22:后端开发，23:前端开发(Web)，24:前端开发(小程序)，25:前端开发(App)，
    26:测试验证，27:缺陷修复，28:UI设计，29:会议，30:公共事务，31:培训，32:研究，33:其它，34:调休请假）
```

## 请求示例

1. 执行 `hcloud ProjectMan AddIssueWorkHours --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan AddIssueWorkHours --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "due_date": "value",
    "start_date": "value",
    "work_hours": 1,
    "work_hours_type_id": 1
  },
  "path": {
    "issue_id": 1,
    "project_id": "value"
  }
}
```

```bash
hcloud ProjectMan AddIssueWorkHours --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  added_work_hours.[N].work_hours_id
    string    工时id
  added_work_hours.[N].issue_id
    integer    工作项id
  added_work_hours.[N].user_name
    string    用户名
  added_work_hours.[N].user_nick_name
    string    用户昵称
  added_work_hours.[N].work_date
    string    工时日期
  added_work_hours.[N].work_hours
    string    工时数
  added_work_hours.[N].work_hours_type_name
    string    工时类型名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"added_work_hours\": [\n    {\n      \"work_hours_id\": \"7da14cf9f3c111eda5a5fa163ec9f6c1\",\n      \"issue_id\": 123456,\n      \"user_name\": \"user_name\",\n      \"user_nick_name\": \"O_O\",\n      \"work_date\": \"2023-05-15\",\n      \"work_hours\": \"2.0\",\n      \"work_hours_type_name\": \"研发设计\"\n    }\n  ]\n}"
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
