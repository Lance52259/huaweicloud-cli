# ListProjectWorkHoursType

查询项目下的工时类型

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v4/projects/{{project_id}}/work-hours-type`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    每页显示的数量，默认显示10条，最多显示100条
  --offset
    optional    integer    query    分页索引，偏移量offset是limit的整数倍，limit=10,offset=0,10,20...
  --status
    optional    integer    query    工时类型状态，支持按状态筛选查询，置空时查询所有工时类型，1表示查询启用的工时类型，2表示查询未启用的工时类型
```

## 请求示例

```bash
hcloud ProjectMan ListProjectWorkHoursType --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  work_hours_types.[N].id
    integer    工时类型id
  work_hours_types.[N].name
    string    工时类型名称
  work_hours_types.[N].status
    integer    工时类型状态，1表示启用中，2表示未启用
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"work_hours_types\": [\n    {\n      \"id\": 21,\n      \"name\": \"研发设计\",\n      \"status\": 1\n    },\n    {\n      \"id\": 22,\n      \"name\": \"后端开发\",\n      \"status\": 1\n    },\n    {\n      \"id\": 23,\n      \"name\": \"前端开发(Web)\",\n      \"status\": 1\n    },\n    {\n      \"id\": 24,\n      \"name\": \"前端开发(小程序)\",\n      \"status\": 1\n    },\n    {\n      \"id\": 25,\n      \"name\": \"前端开发(App)\",\n      \"status\": 1\n    },\n    {\n      \"id\": 26,\n      \"name\": \"测试验证\",\n      \"status\": 1\n    },\n    {\n      \"id\": 27,\n      \"name\": \"缺陷修复\",\n      \"status\": 1\n    }\n  ],\n  \"total\": 7\n}"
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
