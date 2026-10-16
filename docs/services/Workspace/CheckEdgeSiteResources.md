# CheckEdgeSiteResources

校验边缘站点资源。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/check-edge-site-resources`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --availability_zone_id
    required    string    body    可用区id。
  --flavor_id
    optional    string    body    规格id。
  --resource_counts
    optional    integer    body    需要的资源数量。
  --volumes.[N].size
    optional    integer    body    磁盘大小，单位GB。
  --volumes.[N].type
    optional    string    body    磁盘类型。
```

## 请求示例

1. 执行 `hcloud Workspace CheckEdgeSiteResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace CheckEdgeSiteResources --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "availability_zone_id": "value",
    "flavor_id": "value",
    "resource_counts": 1,
    "volumes": [
      {
        "size": 1,
        "type": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace CheckEdgeSiteResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_enough
    integer    配额是否足够1：足够 0 ：不足。
  resource_remainder.[N].type
    string    资源类型。
  resource_remainder.[N].remainder
    integer    剩余数量。
  resource_remainder.[N].need
    integer    所需资源。
  resource_remainder.[N].volume_type
    string    磁盘类型。type为volume_gigabytes时，会返回该字段。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_enough": 1,
  "resource_remainder": [
    {
      "need": 0,
      "remainder": 0,
      "type": "string",
      "volume_type": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
