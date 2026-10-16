# ListShareAppsSnapshot

该接口查询云手机服务器上最新采集的已安装的共享应用快照，采集在云手机服务器上定时每两小时执行一次。
注意存在以下限制：
1.云手机服务器安装不同的共享应用数量不能超过10000个，超过限制不会采集该服务器数据。
2.推送安装的共享应用包名只包含大小写字母、数字、下划线、点，不能以数字和下划线开头，点不能作为结尾且包名中至少有一个点，点后必须以字母开头，长度不超过128。不符合该限制的共享应用包名不会采集。
3.推送安装的共享应用版本只包含字母、数字、连字符、下划线、点，无空格，不能以连字符、点开头，长度不超过32。不符合该限制的共享应用包版本不会采集。
4.同一个服务器上同一个已安装的共享应用版本建议不要超过60个。超过会影响该应用的采集。

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/servers/{{server_id}}/share-apps-snapshot`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_id
    required    string    path    云手机服务器的唯一标识。
  --limit
    optional    integer    query    每页返回的资源个数。取值范围：1~500（默认值为100）。
  --marker
    optional    string    query    分页标记。
  --package_name
    optional    string    query    应用包名称，只包含大小写字母、数字、下划线、点，不能以数字和下划线开头，点不能作为结尾且包名中至少有一个点，长度不超过128
```

## 请求示例

1. 执行 `hcloud CPH ListShareAppsSnapshot --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPH ListShareAppsSnapshot --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "server_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "package_name": "value"
  }
}
```

```bash
hcloud CPH ListShareAppsSnapshot --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  collect_time
    string    采集时间。
  share_apps.[N].package_name
    string    应用包名
  share_apps.[N].versions.[N]
    array<string>    应用对应的版本号列表
  page_info.next_marker
    string    返回下一页查询地址。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "collect_time": "2026-03-11T06:00:00Z",
  "page_info": {
    "next_marker": "Y29tLmFpcWl5aS52aWRlbw"
  },
  "request_id": "9db75f108877fbfbfaf9d41943286759",
  "share_apps": [
    {
      "package_name": "com.aiqiyi.video",
      "versions": [
        "1773113892"
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
