# ListDesktopStatisticsByVersion

查询每个桌面版本下的桌面数量统计信息，支持按版本号过滤。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/desktops/statistics/by-version`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --versions
    optional    array<string>    query    桌面版本号列表，用于过滤指定版本的桌面统计。
```

## 请求示例

1. 执行 `hcloud Workspace ListDesktopStatisticsByVersion --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListDesktopStatisticsByVersion --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "versions": [
      "value1"
    ]
  }
}
```

```bash
hcloud Workspace ListDesktopStatisticsByVersion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  version_statistics.[N].version
    string    桌面版本号。
  version_statistics.[N].os_type
    string    操作系统。
  version_statistics.[N].desktop_count
    integer    该版本下的桌面数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "version_statistics": [
    {
      "desktop_count": 100,
      "version": "1.0.0"
    },
    {
      "desktop_count": 200,
      "version": "2.0.0"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
