# ListProjectTags

查询租户的所有标签集合。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/desktops/tags`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --key
    optional    string    query    查询指定标签key查询，key与value同时传入时，满足其中一个也能查询。
  --limit
    optional    integer    query    用于分页查询，取值范围0-1000，默认值1000。
  --offset
    optional    integer    query    用于分页查询，查询的起始记录序号，从0开始。
  --value
    optional    string    query    查询指定标签value查询，key与value同时传入时，满足其中一个也能查询。
```

## 请求示例

1. 执行 `hcloud Workspace ListProjectTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListProjectTags --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "key": "value",
    "limit": 1,
    "offset": 1,
    "value": "value"
  }
}
```

```bash
hcloud Workspace ListProjectTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tags.[N].key
    string    标签key。
  tags.[N].values.[N]
    array<string>    标签value。
  totalCount
    integer    标签总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tags": [
    {
      "key": "string",
      "values": [
        "string"
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
