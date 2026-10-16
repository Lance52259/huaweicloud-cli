# ListShareFolder

查询共享存储目录。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/persistent-storages/actions/list-share-folders`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --storage_id
    required    string    query    WKS存储ID。
  --limit
    optional    integer    query    单次查询的大小[1-100]。
  --offset
    optional    integer    query    查询的偏移量。
  --path
    optional    string    query    查询名称需满足如下规则:
    1. 可见字符+空格。
    2. 长度0~128个字符。
  --storage_claim_id
    optional    string    query    WKS存储目录声明ID。
```

## 请求示例

1. 执行 `hcloud WorkspaceApp ListShareFolder --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp ListShareFolder --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "path": "value",
    "storage_claim_id": "value",
    "storage_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp ListShareFolder --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数。
  items.[N]
    array<string>    基于WKS存储创建的，文件夹存储声明。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "items": [
    {
      "claim_mode": "SHARE",
      "count": {
        "USER": 0,
        "USER_GROUP": 1
      },
      "delimiter": "/",
      "folder_path": "shares/video/",
      "storage_claim_id": "a0890780-7ef2-4aaf-b56d-b25fb53b717e"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
