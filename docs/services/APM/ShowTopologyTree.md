# ShowTopologyTree

获取应用树。

- 云服务：APM（APM）
- 接口版本：v1
- 请求方式：`GET /v1/apm2/openapi/cmdb/topology-trees/get-topology-trees`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-business-id
    required    integer    header    应用id。
  --business_id
    required    integer    query    应用id。
  --env_keyword
    optional    string    query    环境关键字。
  --env_tag_id
    optional    integer    query    环境标签id。
  --region_id
    optional    string    query    区域id。
```

## 请求示例

1. 执行 `hcloud APM ShowTopologyTree --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APM ShowTopologyTree --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "business_id": 1,
    "env_keyword": "value",
    "env_tag_id": 1,
    "region_id": "value"
  }
}
```

```bash
hcloud APM ShowTopologyTree --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  topology_tree.tree.[N].id
    string    拓扑树节点id。
  topology_tree.tree.[N].parent
    string    拓扑树节点的父节点。
  topology_tree.tree.[N].real_id
    integer    拓扑树节点的实际id。
  topology_tree.tree.[N].name
    string    拓扑树节点名称。
  topology_tree.tree.[N].display_name
    string    拓扑树节点展示名称。
  topology_tree.tree.[N].app_name
    string    组件名称。
  topology_tree.tree.[N].app_id
    integer    组件id。
  topology_tree.tree.[N].is_admin
    boolean    是否是管理节点。
  topology_tree.tree.[N].is_root
    boolean    是否是根节点。
  topology_tree.tree.[N].business_id
    integer    应用id。
  topology_tree.tree.[N].node_type
    string    节点类型。
  topology_tree.tree.[N].region
    string    区域。
  topology_tree.tree.[N].is_default
    boolean    是否是默认的节点。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "topology_tree": {
    "tree": [
      {
        "admin": false,
        "app_id": null,
        "app_name": null,
        "business_id": 162,
        "default": false,
        "display_name": "apm-pu-task",
        "id": "162-55-11",
        "is_admin": false,
        "is_default": false,
        "is_root": false,
        "name": "apm-pu-task",
        "node_type": "APPLICATION",
        "parent": "162-55",
        "real_id": 11,
        "region": null
      },
      {
        "admin": false,
        "app_id": null,
        "app_name": null,
        "business_id": 162,
        "default": false,
        "display_name": "App",
        "id": "162-55",
        "is_admin": false,
        "is_default": false,
        "is_root": false,
        "name": "App",
        "node_type": "SUB_BUSINESS",
        "parent": "162",
        "real_id": 55,
        "region": null
      },
      {
        "admin": false,
        "app_id": null,
        "app_name": null,
        "business_id": 162,
        "default": false,
        "display_name": "LubanApm",
        "id": "162",
        "is_admin": false,
        "is_default": false,
        "is_root": true,
        "name": "LubanApm",
        "node_type": "BUSINESS",
        "parent": null,
        "real_id": 162,
        "region": null
      },
      {
        "admin": false,
        "app_id": 11,
        "app_name": "apm-pu-task",
        "business_id": 162,
        "default": false,
        "display_name": "suzhou-roma-2",
        "id": "162-55-11-11",
        "is_admin": false,
        "is_default": false,
        "is_root": false,
        "name": "suzhou-roma-2",
        "node_type": "ENVIRONMENT",
        "parent": "162-55-11",
        "real_id": 11,
        "region": "suzhou-roma-2"
      }
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
