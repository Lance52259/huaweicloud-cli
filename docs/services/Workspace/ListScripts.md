# ListScripts

查询脚本列表。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/scripts`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    optional    string    query    脚本ID。
  --limit
    optional    integer    query    单次查询的大小[1-100]，默认值10。
  --name
    optional    string    query    脚本名称。
  --offset
    optional    integer    query    查询的偏移量，默认值0。
  --type
    optional    string    query    脚本类型。
```

## 请求示例

1. 执行 `hcloud Workspace ListScripts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListScripts --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "type": "value"
  }
}
```

```bash
hcloud Workspace ListScripts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数。
  scripts.[N].id
    string    脚本ID。
  scripts.[N].name
    string    脚本名称。
  scripts.[N].description
    string    描述。
  scripts.[N].type
    string    脚本类型：POWERSHELL/BAT/SHELL。
  scripts.[N].version
    string    脚本版本。
  scripts.[N].create_time
    string    创建时间。
  scripts.[N].update_time
    string    更新时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "scripts": [
    {
      "create_time": "2024-12-25T07:09:33.224Z",
      "description": "string",
      "id": "string",
      "name": "string",
      "type": "string",
      "update_time": "2024-12-25T07:09:33.224Z",
      "version": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
