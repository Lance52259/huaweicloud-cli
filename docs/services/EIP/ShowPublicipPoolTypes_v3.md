# ShowPublicipPoolTypes

查询公网IP池类型。

- 云服务：EIP（EIP）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/eip/publicip-pool-types`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --description
    optional    string    query    - 功能说明：根据description过滤
  --fields
    optional    string    query    - 功能说明：查询字段，形式为“fields=id&fields=name&...”
    - 支持字段：id/name/size/used/project_id/status/billing_info/created_at/updated_at/type/shared/is_common/description/tags/enterprise_project_id/allow_share_bandwidth_types/public_border_group
  --id
    optional    string    query    - 功能说明：根据id过滤
  --limit
    optional    integer    query    - 功能说明：每页返回的资源个数
    - 取值范围：1~2000
  --marker
    optional    string    query    - 功能说明：分页查询起始的资源ID，为空时为查询第一页
  --name
    optional    string    query    - 功能说明：根据name过滤
  --public_border_group
    optional    string    query    - 功能说明：根据public_border_group过滤
  --size
    optional    integer    query    - 功能说明：根据size过滤
  --sort_dir
    optional    string    query    - 功能说明：排序方向
    - 取值范围：
      - asc 顺序
      - desc 倒序
  --sort_key
    optional    string    query    - 功能说明：排序字段，形式为“sort_key=id&sort_dir=asc”
    - 支持字段：id/name/created_at/updated_at/public_border_group
  --status
    optional    string    query    - 功能说明：根据status过滤
  --type
    optional    string    query    - 功能说明：根据type过滤
```

## 请求示例

1. 执行 `hcloud EIP ShowPublicipPoolTypes/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EIP ShowPublicipPoolTypes/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "description": "value",
    "fields": "value",
    "id": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "public_border_group": "value",
    "size": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "status": "value",
    "type": "value"
  }
}
```

```bash
hcloud EIP ShowPublicipPoolTypes/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  publicip-pool-types.id
    string    - 功能说明：弹性公网IP池类型id
  publicip-pool-types.type
    string    - 功能说明：弹性公网IP池类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "publicip-pool-types": [
    {
      "id": "3e10d228-d4c8-4319-8ae3-4e881db084b2",
      "type": "spec_bgp"
    }
  ],
  "request_id": "4a06c169-cc67-4d94-a786-2d70ef09b100"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
