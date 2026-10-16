# ListInstanceSnapshots

通过此API获取应用组件实例快照信息。

- 云服务：ServiceStage（ServiceStage）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/cas/applications/{{application_id}}/components/{{component_id}}/instances/{{instance_id}}/snapshots`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --application_id
    required    string    path    应用ID。
  --component_id
    required    string    path    组件ID。
  --instance_id
    required    string    path    组件实例ID。
  --limit
    optional    integer    query    指定个数，明确指定的时候用于分页，取值[0, 100]。不指定的时候表示不分页，最多查询1000条记录。
  --offset
    optional    integer    query    指定查询偏移量，默认偏移量为0.
  --order
    optional    string    query    desc/asc，默认desc。
  --snapshot_order_by
    optional    string    query    排序字段，默认按创建时间排序。
    
    排序字段支持枚举值：create_time、version。
```

## 请求示例

1. 执行 `hcloud ServiceStage ListInstanceSnapshots/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ServiceStage ListInstanceSnapshots/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "application_id": "value",
    "component_id": "value",
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "order": "value",
    "snapshot_order_by": "value"
  }
}
```

```bash
hcloud ServiceStage ListInstanceSnapshots/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    快照总数。
  snapshots
    array    快照列表。
  snapshots.create_time
    integer    创建时间。
  snapshots.description
    string    描述。
  snapshots.instance_id
    string    应用组件实例ID。
  snapshots.version
    string    版本号。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 10,
  "snapshots": [
    {
      "create_time": 1571647078435,
      "description": "xxx",
      "instance_id": "945a7ee0-4bd7-4ae6-bb6a-6fe36e866ce0",
      "version": "1.6"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
