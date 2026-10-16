# ListAttachments

查询企业路由器实例下的连接列表。

- 云服务：ER（ER）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/enterprise-router/{{er_id}}/attachments`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --er_id
    required    string    path    企业路由器实例ID
  --limit
    optional    integer    query    每页返回的个数。
    取值范围：0~2000。
  --marker
    optional    string    query    上一页最后一条记录的企业路由器实例的id，为空时为查询第一页。
    使用说明：必须与limit一起使用。
  --resource_id.[N]
    optional    array<string>    query    连接对应的资源ID列表
  --resource_type.[N]
    optional    array<string>    query    - vpc：虚拟私有云
    - vpn：vpn网关
    - vgw：云专线的虚拟网关
    - peering：对等连接，通过云连接CC加载不同区域的企业路由器来创建“对等连接（Peering）”连接
  --sort_dir.[N]
    optional    array<string>    query    返回结果按照升序或降序排列，默认为asc,降序为desc
  --sort_key.[N]
    optional    array<string>    query    按关键字排序，默认按照id排序，可选值:id|name|state
  --state.[N]
    optional    array<string>    query    连接状态:pending|available|modifying|deleting|deleted|failed|pending_acceptance|rejected|initiating_request
```

## 请求示例

1. 执行 `hcloud ER ListAttachments --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ER ListAttachments --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "er_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "resource_id.[N]": [
      "value1"
    ],
    "resource_type.[N]": [
      "value1"
    ],
    "sort_dir.[N]": [
      "value1"
    ],
    "sort_key.[N]": [
      "value1"
    ],
    "state.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud ER ListAttachments --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "attachments": [
    {
      "created_at": "2020-03-11T15:13:31Z",
      "description": "vpc attachment",
      "id": "6f83b848-8331-4271-ac0c-ef94b7686402",
      "name": "vpc-001",
      "project_id": "0605767a9980d5762fbcc00b3537e757",
      "resource_id": "b715e131-3371-4e17-a2de-4f669e24439a",
      "resource_type": "vpc",
      "state": "available",
      "updated_at": "2020-03-11T15:13:31Z"
    },
    {
      "created_at": "2020-03-11T15:13:31Z",
      "description": "for test",
      "id": "6f83b848-8331-4271-ac0c-ef94b7686403",
      "name": "vpc-002",
      "project_id": "0605767a9980d5762fbcc00b3537e757",
      "resource_id": "4b8567f6-358f-4a7f-8cd3-3cbb82c0b25f",
      "resource_type": "vpc",
      "state": "available",
      "updated_at": "2020-03-11T15:13:31Z"
    }
  ],
  "page_info": {
    "current_count": 2,
    "next_marker": "1"
  },
  "request_id": "b715e131-3371-4e17-a2de-4f669e24439a"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
