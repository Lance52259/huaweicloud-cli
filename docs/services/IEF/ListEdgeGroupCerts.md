# ListEdgeGroupCerts

查询边缘节点组证书列表

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/edgemgr/groups/{{group_id}}/certs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    optional    string    header    铂金版实例ID，专业版实例为空值
  --group_id
    required    string    path    边缘节点组ID
  --limit
    optional    integer    query    查询返回记录的数量限制
  --offset
    optional    integer    query    偏移量，表示查询该偏移量后面的记录
```

## 请求示例

1. 执行 `hcloud IEF ListEdgeGroupCerts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEF ListEdgeGroupCerts --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "group_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud IEF ListEdgeGroupCerts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    object    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "groupcerts": [
    {
      "ca": "",
      "cert_remaining_valid_time": 3584,
      "certificate": "",
      "created_at": "2022-08-25 11:04:47.211793039 +0000 UTC",
      "description": "",
      "group_id": "e4f9c0d6-e1d7-41d5-a108-f38aa8372ffd",
      "id": "d84da122-9dce-4deb-9959-8bb9d73e0ab5",
      "is_deleted": false,
      "name": "group1",
      "package": "",
      "private_key": "",
      "project_id": "ed202955e111444e8ced21a1bd75fc59",
      "serial_num": "",
      "type": "application",
      "updated_at": "2022-08-25 11:04:47.211793039 +0000 UTC"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
