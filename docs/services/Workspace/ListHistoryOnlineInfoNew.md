# ListHistoryOnlineInfoNew

该接口用于查询登录人数，注意查询参数不可全空。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/connections/online-users`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --end_time
    optional    string    query    查询的结束时间。指定该参数后，返回的结果为此时间之前的所有登录记录。时间格式如：“2016-08-20T21:11Z”。起始时间不为空时，终止时间为必填参数。类型查询优先于时间查询。类型查询和时间查询必须有一个存在。
  --query_type
    optional    string    query    查询类型，类型查询优先于时间查询。类型查询和时间查询必须有一个存在。
    -MONTH：按月查询。
    -WEEK：按周查询。
    -DAY：按天查询。
  --start_time
    optional    string    query    查询的起始时间。指定该参数后，返回的结果为此时间之后的所有登录记录。时间格式如：“2016-08-20T21:11Z”。终止时间不为空时，起始时间为必填参数。类型查询优先于时间查询。类型查询和时间查询必须有一个存在。
```

## 请求示例

```bash
hcloud Workspace ListHistoryOnlineInfoNew --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  time_counts.[N]
    array<string>    返回前端历史登录信息。查询的时间和计数之间用冒号分隔。查询的时间，按Day查询或时间段在同一天时，按小时计数，其他场景为按天计数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "time_counts": [
    "00:00 : 0",
    "01:00 : 0",
    "02:00 : 0",
    "03:00 : 0",
    "04:00 : 0",
    "05:00 : 0",
    "06:00 : 0",
    "07:00 : 0",
    "08:00 : 0",
    "09:00 : 0",
    "10:00 : 0"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
