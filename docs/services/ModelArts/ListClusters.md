# ListClusters

查询专属资源池列表。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/clusters`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_name
    optional    string    query    集群名称，默认不过滤集群名。
  --limit
    optional    integer    query    指定每一页返回的最大条目数，默认为1000。
  --offset
    optional    integer    query    分页列表的起始页，默认为0。
  --order
    optional    string    query    排序方式，枚举值如下：
    - asc: 递增排序
    - desc: 递减排序，默认值
  --sort_by
    optional    string    query    指定排序字段，枚举值如下：
    - created_at: 创建时间，默认值。
    - cluster_name: 集群名称。
  --status
    optional    string    query    集群状态，默认不过滤状态。
```

## 请求示例

1. 执行 `hcloud ModelArts ListClusters --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ListClusters --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_name": "value",
    "limit": 1,
    "offset": 1,
    "order": "value",
    "sort_by": "value",
    "status": "value"
  }
}
```

```bash
hcloud ModelArts ListClusters --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    不分页的情况下符合查询条件的总集群数量。
  count
    integer    当前查询结果的集群数量，不设置offset、limit查询参数时，count与total相同。
  clusters.[N].owner
    string    集群归属用户。
  clusters.[N].cluster_name
    string    集群名称。
  clusters.[N].period_num
    integer    对应订购周期的个数，仅当集群为包周期类型时返回。
  clusters.[N].created_at
    integer    集群创建时间，距“1970.1.1 0:0:0 UTC”的毫秒数。
  clusters.[N].description
    string    集群备注。
  clusters.[N].project
    string    集群归属项目。
  clusters.[N].allocatable_memory
    integer    可使用的内存数。
  clusters.[N].cluster_id
    string    集群ID。
  clusters.[N].nodes.available_count
    integer    可用节点数。
  clusters.[N].nodes.count
    integer    节点数。
  clusters.[N].nodes.specification
    string    节点规格。
  clusters.[N].allocatable_cpu_cores
    number    可使用的CPU核数。
  clusters.[N].product_id
    string    产品ID，仅当集群为包周期类型时返回。
  clusters.[N].allocatable_gpus
    number    可使用的GPU核数。
  clusters.[N].order_id
    string    购买产品的订单ID，仅当集群为包周期类型时返回。
  clusters.[N].period_type
    string    订购周期类型，取值year或month，仅当集群为包周期类型时返回。
  clusters.[N].tenant
    string    集群归属租户。
  clusters.[N].status
    string    集群状态，取值为：
    - deploying：部署中
    - running：运行中
    - concerning：告警
    - abnormal：异常
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "clusters": [
    {
      "allocatable_cpu_cores": 5.5,
      "allocatable_gpus": 0.5,
      "allocatable_memory": 4096,
      "cluster_id": "ff808081673fbb3d01673fbb824d0000",
      "cluster_name": "my-cluster",
      "created_at": 1574923077927,
      "description": "",
      "nodes": {
        "available_count": 1,
        "count": 1,
        "specification": "modelarts.vm.cpu.8ud"
      },
      "owner": "owner_id",
      "project": "project_id",
      "status": "running",
      "tenant": "tenant_id"
    }
  ],
  "count": 1,
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
