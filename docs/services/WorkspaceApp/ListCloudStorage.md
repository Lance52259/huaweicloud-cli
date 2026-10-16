# ListCloudStorage

查询云存储。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cloud-storages`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    单次查询的大小[1-100]。
  --name
    optional    string    query    查询名称，模糊匹配。
  --offset
    optional    integer    query    查询的偏移量。
  --storage_id
    optional    string    query    云存储id。
```

## 请求示例

1. 执行 `hcloud WorkspaceApp ListCloudStorage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp ListCloudStorage --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1,
    "storage_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp ListCloudStorage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数。
  items.[N].id
    string    云存储id。
  items.[N].name
    string    云存储名称。
  items.[N].project_config_id
    string    云存储id。
  items.[N].cluster_group_id
    string    sfs集群ID。
  items.[N].create_time
    string    创建时间。
  items.[N].user_claim_count
    integer    个人目录声明数量。
  items.[N].share_claim_count
    integer    共享目录声明数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "items": [
    {
      "create_time": "2023-06-08T07:08:09.412Z",
      "id": "94b8e5c7-008f-40d7-b59a-084de3638286",
      "name": "user-file-persistent",
      "project_config_id": "111ed8f4-2223-4b04-a4d1-12345a2f30d8",
      "share_claim_count": 0,
      "user_claim_count": 0
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
