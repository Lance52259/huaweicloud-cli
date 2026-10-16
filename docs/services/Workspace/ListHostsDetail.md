# ListHostsDetail

展示云办公主机列表的详情。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/hosts`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --availability_zone
    optional    string    query    云办公主机所属区域。
  --changes_since
    optional    string    query    过滤指定时间起状态变更的专属主机。
    日期和时间戳的格式为ISO 8601：CCYY-MM-DDThh:mm:ss±hh:mm
    如果包含“hh:mm”值，则将时区作为UTC的偏移量返回。例如，“2015-08-27T09:49:58-05:00”。如果您省略时区，则假定为UTC时区。
  --enterprise_project_id
    optional    string    query    企业项目ID。
  --host_id
    optional    string    query    云办公主机的id。
  --host_type
    optional    string    query    类型。
  --host_type_name
    optional    string    query    云办公主机类型名称。
  --limit
    optional    integer    query    每页显示的数量。
  --marker
    optional    string    query    上一页显示的最后记录的id，与offset同时使用时不生效。
  --name
    optional    string    query    云办公主机名称。
  --offset
    optional    integer    query    用于分页查询，查询的起始记录序号，从0开始。
  --sort_field
    optional    string    query    排序字段名称，需要结合sort_type字段一起使用。
    - instance_total 云办公主机上的实例总数
    - available_vcpus 云办公主机可用的vCPU核数
    - available_memory 云办公主机可用的内存大小
  --sort_type
    optional    string    query    排序类型，默认升序，需要结合sort_field字段一起使用。
    - ASC 升序。
    - DESC 降序。
  --state
    optional    string    query    云办公主机状态，available-可用的，fault-错误的，released-释放的。
```

## 请求示例

1. 执行 `hcloud Workspace ListHostsDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListHostsDetail --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "availability_zone": "value",
    "changes_since": "value",
    "enterprise_project_id": "value",
    "host_id": "value",
    "host_type": "value",
    "host_type_name": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "offset": 1,
    "sort_field": "value",
    "sort_type": "value",
    "state": "value"
  }
}
```

```bash
hcloud Workspace ListHostsDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  dedicated_hosts.[N].dedicated_host_id
    string    云办公主机ID。
  dedicated_hosts.[N].name
    string    云办公主机的名称。
  dedicated_hosts.[N].auto_placement
    string    在创建云服务器时（未指定专属主机ID），是否允许云服务器自动分配在一台可用的云办公主机上。取值范围：“on”或“off”。
  dedicated_hosts.[N].availability_zone
    string    云办公主机的区域。
  dedicated_hosts.[N].host_properties.vcpus
    integer    云办公主机的vCPUs个数。
  dedicated_hosts.[N].host_properties.cores
    integer    云办公主机的物理核数。
  dedicated_hosts.[N].host_properties.sockets
    integer    云办公主机的物理套接字数量。
  dedicated_hosts.[N].host_properties.memory
    integer    云办公主机的物理内存大小。
  dedicated_hosts.[N].host_properties.host_type
    string    云办公主机类型。
  dedicated_hosts.[N].host_properties.host_type_name
    string    云办公主机类型名称。
  dedicated_hosts.[N].host_properties.available_instance_capacities.[N].flavor
    string    规格id。
  dedicated_hosts.[N].product_id
    string    云办公主机的产品id。
  dedicated_hosts.[N].order_id
    string    云办公主机的订单id。
  dedicated_hosts.[N].resource_type
    string    云服务资源类型。
  dedicated_hosts.[N].state
    string    云办公主机状态，该参数取值可以为：“available”、“fault”或“released”。
  dedicated_hosts.[N].available_vcpus
    integer    云办公主机可用的vCPU核数。
  dedicated_hosts.[N].available_memory
    integer    云办公主机可用的内存大小。
  dedicated_hosts.[N].instance_total
    integer    云办公主机上的实例总数。
  dedicated_hosts.[N].allocated_at
    string    云办公主机的分配时间。
  dedicated_hosts.[N].released_at
    string    云办公主机的释放时间。
  dedicated_hosts.[N].instance_uuids.[N]
    array<string>    专属主机上的实例UUID。
  dedicated_hosts.[N].enterprise_project_id
    string    企业项目ID。
  dedicated_hosts.[N].project_id
    string    项目ID。
  total
    integer    总共条数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "dedicated_hosts": [
    {
      "allocated_at": "2016-10-10T14:35:47Z",
      "auto_placement": "off",
      "available_memory": 1073201821,
      "available_vcpus": 20,
      "dedicated_host_id": "ab910cf0daebca90c4001",
      "host_properties": {
        "available_instance_capacities": [
          {
            "flavor": "h1.large"
          },
          {
            "flavor": "h1.2large"
          },
          {
            "flavor": "h1.4large"
          },
          {
            "flavor": "h1.8large"
          }
        ],
        "cores": 12,
        "host_type": "h1",
        "host_type_name": "High performance",
        "memory": 1073741824,
        "sockets": 2,
        "vcpus": 36
      },
      "instance_total": 2,
      "name": "high performance servers1",
      "product_id": "workspace.wdh.dg1.p02",
      "project_id": "9c53a566cb3443ab910cf0daebca90c4",
      "state": "available"
    },
    {
      "allocated_at": "2016-10-10T14:35:47Z",
      "auto_placement": "off",
      "available_memory": 1073101821,
      "available_vcpus": 20,
      "dedicated_host_id": "ab910cf0daebca90c4002",
      "host_properties": {
        "available_instance_capacities": [
          {
            "flavor": "h1.large"
          },
          {
            "flavor": "h1.2large"
          },
          {
            "flavor": "h1.4large"
          },
          {
            "flavor": "h1.8large"
          }
        ],
        "cores": 12,
        "host_type": "h1",
        "host_type_name": "High performance",
        "memory": 1073741824,
        "sockets": 2,
        "vcpus": 36
      },
      "instance_total": 3,
      "name": "high performance servers2",
      "product_id": "workspace.wdh.dg1.p02",
      "project_id": "9c53a566cb3443ab910cf0daebca90c4",
      "state": "available"
    }
  ],
  "total": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
