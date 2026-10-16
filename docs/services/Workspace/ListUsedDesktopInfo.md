# ListUsedDesktopInfo

查询使用桌面的时长。已废弃，不推荐使用。统计数据推荐使用[查询桌面使用情况统计数据接口](https://console.huaweicloud.com/apiexplorer/#/openapi/Workspace/doc?api=ListDesktopUsageMetric)和[查询用户使用统计数据接口](https://console.huaweicloud.com/apiexplorer/#/openapi/Workspace/doc?api=ListUserUsageMetric)。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/desktops/statistics/used`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --desktop_ids.[N]
    optional    array<string>    body    桌面id集合。
  --desktop_user_domain
    optional    string    body    桌面的用户所属域。默认为主域。
  --desktop_username
    optional    string    body    若传桌面的用户名，则查询使用时间只有该用户的使用时间。
  --end_time
    optional    string    body    结束时间，格式：yyyy-MM-dd（UTC时间，不传查默认最近15天）最多查31天数据。
  --group_by_type
    optional    string    body    统计方式，不传则默认按天。可选值为：
    - DAY: 按天。
    - HOUR: 按小时。
  --limit
    optional    integer    body    查询结果中想要返回的信息条目数量,用于分页查询，取值范围0-100，默认值100。
  --offset
    optional    integer    body    从查询结果中的第几条数据开始返回,用于分页查询，取值范围0-2147483647，默认从0开始。
  --start_time
    optional    string    body    开始时间，格式：yyyy-MM-dd（UTC时间，不传查默认最近15天）最多查31天数据。
```

## 请求示例

1. 执行 `hcloud Workspace ListUsedDesktopInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListUsedDesktopInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "desktop_ids": [
      {}
    ],
    "desktop_user_domain": "value",
    "desktop_username": "value",
    "end_time": "value",
    "group_by_type": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace ListUsedDesktopInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  desktop_used_info_list.[N].desktop_id
    string    桌面Id。
  desktop_used_info_list.[N].desktop_username
    string    使用的用户。
  desktop_used_info_list.[N].used_info_list.[N].date
    string    日期，格式：yyyy-MM-dd（UTC时间）。
  desktop_used_info_list.[N].used_info_list.[N].use_time
    string    总共在线时间单位:小时数（h）,精确到两位小数，如：1.32。
  total_count
    integer    总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "desktop_used_info_list": [
    {
      "desktop_id": "c6e6dbd7-c950-471d-a6a7-01d0fb62f450",
      "used_info_list": [
        {
          "date": "2022-12-09",
          "use_time": 12.62
        },
        {
          "date": "2022-12-10",
          "use_time": 2.62
        },
        {
          "date": "2022-12-11",
          "use_time": 1.02
        },
        {
          "date": "2022-12-12",
          "use_time": 0
        },
        {
          "date": "2022-12-13",
          "use_time": 0
        },
        {
          "date": "2022-12-14",
          "use_time": 3.87
        },
        {
          "date": "2022-12-15",
          "use_time": 3.56
        }
      ]
    },
    {
      "desktop_id": "d5367f84-1d64-498e-9b92-093002ac6ce9",
      "used_info_list": [
        {
          "date": "2022-12-09",
          "use_time": 10.56
        },
        {
          "date": "2022-12-10",
          "use_time": 1.38
        },
        {
          "date": "2022-12-11",
          "use_time": 0
        },
        {
          "date": "2022-12-12",
          "use_time": 0
        },
        {
          "date": "2022-12-13",
          "use_time": 0
        },
        {
          "date": "2022-12-14",
          "use_time": 3.87
        },
        {
          "date": "2022-12-15",
          "use_time": 3.56
        }
      ]
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
