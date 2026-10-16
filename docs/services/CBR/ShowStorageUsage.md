# ShowStorageUsage

查询容量统计

- 云服务：CBR（CBR）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/storage_usage`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    查询条数
  --offset
    optional    integer    query    偏移值
  --resource_id
    optional    string    query    支持按照备份对象ID过滤
  --resource_type
    optional    string    query    支持按照备份对象类型过滤
```

## 请求示例

1. 执行 `hcloud CBR ShowStorageUsage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBR ShowStorageUsage --skeleton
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
    "resource_id": "value",
    "resource_type": "value"
  }
}
```

```bash
hcloud CBR ShowStorageUsage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resource_count
    integer    满足过滤条件的资源总条数
  storage_usage.[N].backup_count
    integer    备份数量
  storage_usage.[N].backup_size
    integer    备份容量
  storage_usage.[N].resource_id
    string    资源ID
  storage_usage.[N].resource_name
    string    资源名称
  storage_usage.[N].resource_type
    string    资源类型
  storage_usage.[N].backup_size_multiaz
    integer    多AZ备份大小
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resource_count": 1,
  "storage_usage": [
    {
      "backup_count": 1,
      "backup_size": 0,
      "resource_id": "89d466e5-b7f9-4e45-807a-d5f17f44fc84",
      "resource_name": "ECS_name",
      "resource_type": "OS::Nova::Server"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
