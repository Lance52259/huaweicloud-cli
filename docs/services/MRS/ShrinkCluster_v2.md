# ShrinkCluster

对MRS集群进行缩容。

- 云服务：MRS（MRS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/clusters/{{cluster_id}}/shrink`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID
  --node_group_name
    required    string    body    节点组名称
  --az_code
    optional    string    body    支持跨AZ场景下的扩缩容，可以传入多个AZ，逗号分隔，如果为空或“”表示非跨AZ场景，不进行跨AZ扩缩容校验。
  --count
    optional    integer    body    缩容节点数量，如果是指定节点缩容，则该参数可以不填。
  --force_delete
    optional    boolean    body    启用该参数时，如果缩容失败或者节点为异常状态，会进行强制删除主机操作。如果resource_id不为空，该值默认为true。 如果resource_ids为空，则默认为false。
  --resource_ids.[N]
    optional    array<string>    body    缩容节点时指定待删除节点的资源ID列表。
    resource_ids为空时，按照系统规则自动选择删除节点。
    仅支持删除状态异常的ecs节点。
    会针对指定节点进行强制删除。
    可通过查询主机接口获取resource_id。
```

## 请求示例

1. 执行 `hcloud MRS ShrinkCluster/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MRS ShrinkCluster/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "az_code": "value",
    "count": 1,
    "force_delete": true,
    "node_group_name": "value",
    "resource_ids": [
      {}
    ]
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud MRS ShrinkCluster/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    string    更新映射请求操作结果，succeeded为操作成功，failed为操作失败
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
