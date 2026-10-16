# ListUnusedDesktops

查询在指定时间段未使用的桌面。已废弃，不推荐使用。统计数据推荐使用[查询桌面使用情况统计数据接口](https://console.huaweicloud.com/apiexplorer/#/openapi/Workspace/doc?api=ListDesktopUsageMetric)和[查询用户使用统计数据接口](https://console.huaweicloud.com/apiexplorer/#/openapi/Workspace/doc?api=ListUserUsageMetric)。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/desktops/statistics/unused`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --end_time
    optional    string    query    结束时间：由日期加时间组成，UTC格式，格式：yyyy-MM-ddTHH:mm:ss.SSSZ，若未输入，则查询现在到前一天的未使用的桌面。
  --limit
    optional    integer    query    查询结果中想要返回的信息条目数量,用于分页查询，取值范围0-2000，默认值1000。
  --offset
    optional    integer    query    从查询结果中的第几条数据开始返回,用于分页查询，取值范围0-2000，默认从0开始。
  --start_time
    optional    string    query    开始时间：由日期加时间组成，UTC格式，格式：yyyy-MM-ddTHH:mm:ss.SSSZ，若未输入，则查询现在到前一天的未使用的桌面。
```

## 请求示例

1. 执行 `hcloud Workspace ListUnusedDesktops --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListUnusedDesktops --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value"
  }
}
```

```bash
hcloud Workspace ListUnusedDesktops --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  unused_desktops.[N].desktop_id
    string    桌面id。
  unused_desktops.[N].compute_name
    string    桌面名称。
  unused_desktops.[N].create_time
    string    桌面创建时间。
  unused_desktops.[N].disconnect_time
    string    最近一次断连时间。
  total_count
    integer    总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total_count": 2,
  "unused_desktops": [
    {
      "compute_name": "ZYZ08",
      "create_time": "2022-08-08T02:34:05.202Z",
      "desktop_id": "e0367f84-1d64-498e-9b92-093002ac3ce8",
      "disconnect_time": "2022-08-08T02:39:00.000Z"
    },
    {
      "compute_name": "wangyan8301",
      "create_time": "2022-08-08T02:34:05.202Z",
      "desktop_id": "b8eb2ac0-4540-4409-857f-df5e2de07546",
      "disconnect_time": "2022-08-08T02:39:00.000Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
