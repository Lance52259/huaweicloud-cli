# ListNodes

查询集群节点列表。

- 云服务：MRS（MRS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/clusters/{{cluster_id}}/nodes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID。
  --internal_ip
    optional    string    query    指定内网IP。
  --limit
    optional    integer    query    返回结果中每页显示条数。缺省值：10。
  --node_group
    optional    string    query    要查询的节点组名称。
  --node_name
    optional    string    query    指定节点名称，支持模糊搜索。
  --offset
    optional    integer    query    表示作业列表从该偏移量开始查询。缺省值：1。
  --query_ecs_detail
    optional    boolean    query    是否查询ECS详情信息，会涉及对ECS接口调用。
  --query_node_detail
    optional    boolean    query    是否查询节点详情。该字段设为true时可能会影响接口性能。
  --sort_dir
    optional    string    query    列表排序方式，desc为降序，asc为升序。
  --sort_key
    optional    string    query    排序键，支持对节点名称排序。
```

## 请求示例

1. 执行 `hcloud MRS ListNodes/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MRS ListNodes/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "internal_ip": "value",
    "limit": 1,
    "node_group": "value",
    "node_name": "value",
    "offset": 1,
    "query_ecs_detail": true,
    "query_node_detail": true,
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

```bash
hcloud MRS ListNodes/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  nodes.[N].node_name
    string    节点名称，对应manager里的节点名称。
  nodes.[N].resource_id
    string    资源id。确定节点的唯一性，包周期节点可用于计费的查询。
  nodes.[N].node_group_name
    string    节点组名称。
  nodes.[N].node_type
    string    节点类型。Task、Core、Master等。
  nodes.[N].billing_type
    string    on-period包周期或者on-quantity按需。
  nodes.[N].deployment_type
    string    部署类型。支持Server主机类型。
  nodes.[N].server_info.server_id
    string    服务器ID。
  nodes.[N].server_info.server_name
    string    服务器名称。
  nodes.[N].server_info.server_type
    string    ECS或者BMS。
  nodes.[N].server_info.data_volumes.[N].type
    string    磁盘类型。
    - SATA：普通IO磁盘类型。
    - SAS：高IO磁盘类型。
    - SSD：超高IO磁盘类型。
    - GPSSD：通用型SSD磁盘类型
  nodes.[N].server_info.data_volumes.[N].size
    integer    磁盘大小。单位为GB。
  nodes.[N].server_info.data_volumes.[N].count
    integer    磁盘数量。
  nodes.[N].server_info.root_volume.type
    string    磁盘类型。
    - SATA：普通IO磁盘类型。
    - SAS：高IO磁盘类型。
    - SSD：超高IO磁盘类型。
    - GPSSD：通用型SSD磁盘类型
  nodes.[N].server_info.root_volume.size
    integer    磁盘大小。单位为GB。
  nodes.[N].server_info.root_volume.count
    integer    磁盘数量。
  nodes.[N].server_info.cpu_type
    string    CPU类型。x86或者ARM。
  nodes.[N].server_info.cpu
    string    CPU大小。
  nodes.[N].server_info.mem
    string    内存大小。
  nodes.[N].server_info.internal_ip
    string    内部IP。
  nodes.[N].cce_info.pod_name
    string    pod名称。
  nodes.[N].cce_info.pod_ip
    string    pod的IP。
  nodes.[N].cce_info.pod_id
    string    pod的ID。
  nodes.[N].cce_info.cce_cluster_id
    string    容器集群ID。对应CCE集群ID。
  nodes.[N].cce_info.cce_namespace
    string    容器集群命名空间。
  nodes.[N].cce_info.cce_node_ip
    string    cce节点IP。
  nodes.[N].tags.[N].key
    string    键。
    - 最大长度36个unicode字符，不能为空字符串。
    - 标签的key值不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”，且首尾字符不能为空格。
    - 同一资源的key值不能重复。
  nodes.[N].tags.[N].value
    string    值。
    - 最大长度43个unicode字符，可以为空字符串。
    - 标签的value值不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”，且首尾字符不能为空格。
  nodes.[N].node_detail.running_status
    string    运行状态。
  nodes.[N].node_detail.cpu_usage
    string    CPU使用率。
  nodes.[N].node_detail.memory_usage
    string    内存使用率。
  nodes.[N].node_detail.disk_usage
    string    硬盘使用率。
  nodes.[N].node_detail.total_memory
    string    总内存。单位MB。
  nodes.[N].node_detail.available_memory
    string    可用内存。单位MB。
  nodes.[N].node_detail.total_hard_disk_space
    string    总硬盘空间。单位GB。
  nodes.[N].node_detail.available_hard_disk_space
    string    可用硬盘空间。单位GB。
  nodes.[N].node_detail.network_read
    string    网络读取速度。单位Byte/s。
  nodes.[N].node_detail.network_write
    string    网络写入速度。单位Byte/s。
  nodes.[N].node_status
    string    节点状态。对应页面上的操作状态。
  nodes.[N].component_infos.[N].id
    string    组件ID。
  nodes.[N].component_infos.[N].name
    string    组件名。
  nodes.[N].component_infos.[N].instance_group_name
    string    组件所在组名称。
  nodes.[N].component_infos.[N].running_status
    string    运行状态。
  nodes.[N].component_infos.[N].ha_status
    string    HA状态。
  nodes.[N].component_infos.[N].config_status
    string    配置状态。
  nodes.[N].component_infos.[N].role_name
    string    角色。
  nodes.[N].component_infos.[N].role_short_name
    string    角色缩写。
  nodes.[N].component_infos.[N].role_type
    string    角色类型。
  nodes.[N].component_infos.[N].service_name
    string    服务名。
  nodes.[N].component_infos.[N].pair_name
    string    对名。
  nodes.[N].component_infos.[N].relation_pairs
    string    关联对。
  nodes.[N].component_infos.[N].support_decom
    string    是否支持Decom。
  nodes.[N].component_infos.[N].support_reinstall
    string    是否支持重装。
  nodes.[N].component_infos.[N].support_collect_stack_info
    string    是否支持收集堆栈信息。
  node_total
    integer    节点数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "node_total": 3,
  "nodes": [
    {
      "billing_type": "on-quantity",
      "deployment_type": "SERVER",
      "node_group_name": "master_node_default_group",
      "node_name": "node-master2neMl.mrs-pudw.com",
      "node_status": "started",
      "node_type": "Master",
      "resource_id": "6f7c9ca1-50f3-448a-9133-1c8b1a2962df",
      "server_info": {
        "cpu_type": "X86",
        "data_volumes": [
          {
            "count": 2,
            "size": 600,
            "type": "SAS"
          }
        ],
        "internal_ip": "10.174.155.23",
        "root_volume": {
          "count": 1,
          "size": 480,
          "type": "SAS"
        },
        "server_id": "4e25273d-de1e-4577-931f-8dcc3cad4a14",
        "server_name": "f0a91b14-8884-4ba1-9e8d-0a21086c0ab4_node_master2neMl.mrs_pudw.com",
        "server_type": "ECS"
      },
      "tags": []
    },
    {
      "billing_type": "on-quantity",
      "deployment_type": "SERVER",
      "node_group_name": "master_node_default_group",
      "node_name": "node-master3tfCK.mrs-pudw.com",
      "node_status": "started",
      "node_type": "Master",
      "resource_id": "b0c20ead-cef2-436f-adbc-c58f6a829ffe",
      "server_info": {
        "cpu_type": "X86",
        "data_volumes": [
          {
            "count": 2,
            "size": 600,
            "type": "SAS"
          }
        ],
        "internal_ip": "10.174.155.204",
        "root_volume": {
          "count": 1,
          "size": 480,
          "type": "SAS"
        },
        "server_id": "9a237ca2-f112-46a7-9204-50b17cab7556",
        "server_name": "f0a91b14-8884-4ba1-9e8d-0a21086c0ab4_node_master3tfCK.mrs_pudw.com",
        "server_type": "ECS"
      },
      "tags": []
    },
    {
      "billing_type": "on-quantity",
      "deployment_type": "SERVER",
      "node_group_name": "master_node_default_group",
      "node_name": "node-master1ExVK.mrs-pudw.com",
      "node_status": "started",
      "node_type": "Master",
      "resource_id": "6df27159-df5c-41c6-8170-b8d1e66527df",
      "server_info": {
        "cpu_type": "X86",
        "data_volumes": [
          {
            "count": 2,
            "size": 600,
            "type": "SAS"
          }
        ],
        "internal_ip": "10.174.155.78",
        "root_volume": {
          "count": 1,
          "size": 480,
          "type": "SAS"
        },
        "server_id": "f4f81bdc-3f0b-44e1-88d6-4178d1343824",
        "server_name": "f0a91b14-8884-4ba1-9e8d-0a21086c0ab4_node_master1ExVK.mrs_pudw.com",
        "server_type": "ECS"
      },
      "tags": []
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
