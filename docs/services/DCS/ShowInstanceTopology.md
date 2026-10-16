# ShowInstanceTopology

查询集群实例拓扑关系图。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/nodes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**：
    实例ID。可通过DCS控制台进入实例详情界面查看。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud DCS ShowInstanceTopology --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  redis_server.[N].node_id
    string    **参数解释**：
    节点ID。
    **取值范围**：
    不涉及。
  redis_server.[N].node_name
    string    **参数解释**：
    节点名称。
    **取值范围**：
    不涉及。
  redis_server.[N].ip
    string    **参数解释**：
    节点IP。
    **取值范围**：
    不涉及。
  redis_server.[N].port
    string    **参数解释**：
    节点端口。
    **取值范围**：
    不涉及。
  redis_server.[N].node_type
    string    **参数解释**：
    节点主从角色。
    **取值范围**：
    master：主节点
    slave：从节点
    proxy：proxy节点
  redis_server.[N].max_memory
    string    **参数解释**：
    总内存，单位：MB。
    **取值范围**：
    不涉及。
  redis_server.[N].used_memory
    string    **参数解释**：
    已使用的内存，单位：MB。
    **取值范围**：
    不涉及。
  redis_server.[N].qps
    string    **参数解释**：
    每秒查询率。
    **取值范围**：
    不涉及。
  redis_server.[N].bandwidth.input
    string    上行带宽，单位kbit/s
  redis_server.[N].bandwidth.output
    string    下行带宽，单位kbit/s
  redis_server.[N].db_num
    string    **参数解释**：
    该实例的DB数量。
    **取值范围**：
    不涉及。
  redis_server.[N].dbs.db_idx
    string    **参数解释**：
    db索引值。
    **取值范围**：
    不涉及。
  redis_server.[N].dbs.keys
    string    **参数解释**：
    节点键数量。
    **取值范围**：
    不涉及。
  redis_server.[N].dbs.expires
    string    **参数解释**：
    节点过期键数量。
    **取值范围**：
    不涉及。
  redis_server.[N].dbs.avg_ttl
    string    **参数解释**：
    节点键的平均过期时间。
    **取值范围**：
    不涉及。
  redis_server.[N].relation_ip
    string    **参数解释**：
    关联IP。
    **取值范围**：
    不涉及。
  redis_server.[N].relation_port
    string    **参数解释**：
    关联端口。
    **取值范围**：
    不涉及。
  redis_server.[N].group_id
    string    **参数解释**：
    分片ID。
    **取值范围**：
    不涉及。
  redis_server.[N].status
    string    **参数解释**：
    节点状态。
    **取值范围**：
    不涉及。
  redis_server.[N].dims.dim_k
    string    **参数解释**：
    CES监控维度路由。
    **取值范围**：
    不涉及。
  redis_server.[N].dims.dim_v
    string    **参数解释**：
    CES监控维度ID。
    **取值范围**：
    不涉及。
  cluster_lvs.[N].node_id
    string    **参数解释**：
    节点ID。
    **取值范围**：
    不涉及。
  cluster_lvs.[N].node_name
    string    **参数解释**：
    节点名称。
    **取值范围**：
    不涉及。
  cluster_lvs.[N].ip
    string    **参数解释**：
    节点IP。
    **取值范围**：
    不涉及。
  cluster_lvs.[N].port
    string    **参数解释**：
    节点端口。
    **取值范围**：
    不涉及。
  cluster_lvs.[N].node_type
    string    **参数解释**：
    节点主从角色。
    **取值范围**：
    master：主节点
    slave：从节点
    proxy：proxy节点
  cluster_lvs.[N].max_memory
    string    **参数解释**：
    总内存，单位：MB。
    **取值范围**：
    不涉及。
  cluster_lvs.[N].used_memory
    string    **参数解释**：
    已使用的内存，单位：MB。
    **取值范围**：
    不涉及。
  cluster_lvs.[N].qps
    string    **参数解释**：
    每秒查询率。
    **取值范围**：
    不涉及。
  cluster_lvs.[N].bandwidth.input
    string    上行带宽，单位kbit/s
  cluster_lvs.[N].bandwidth.output
    string    下行带宽，单位kbit/s
  cluster_lvs.[N].db_num
    string    **参数解释**：
    该实例的DB数量。
    **取值范围**：
    不涉及。
  cluster_lvs.[N].dbs.db_idx
    string    **参数解释**：
    db索引值。
    **取值范围**：
    不涉及。
  cluster_lvs.[N].dbs.keys
    string    **参数解释**：
    节点键数量。
    **取值范围**：
    不涉及。
  cluster_lvs.[N].dbs.expires
    string    **参数解释**：
    节点过期键数量。
    **取值范围**：
    不涉及。
  cluster_lvs.[N].dbs.avg_ttl
    string    **参数解释**：
    节点键的平均过期时间。
    **取值范围**：
    不涉及。
  cluster_lvs.[N].relation_ip
    string    **参数解释**：
    关联IP。
    **取值范围**：
    不涉及。
  cluster_lvs.[N].relation_port
    string    **参数解释**：
    关联端口。
    **取值范围**：
    不涉及。
  cluster_lvs.[N].group_id
    string    **参数解释**：
    分片ID。
    **取值范围**：
    不涉及。
  cluster_lvs.[N].status
    string    **参数解释**：
    节点状态。
    **取值范围**：
    不涉及。
  cluster_lvs.[N].dims.dim_k
    string    **参数解释**：
    CES监控维度路由。
    **取值范围**：
    不涉及。
  cluster_lvs.[N].dims.dim_v
    string    **参数解释**：
    CES监控维度ID。
    **取值范围**：
    不涉及。
  cluster_admin.[N].node_id
    string    **参数解释**：
    节点ID。
    **取值范围**：
    不涉及。
  cluster_admin.[N].node_name
    string    **参数解释**：
    节点名称。
    **取值范围**：
    不涉及。
  cluster_admin.[N].ip
    string    **参数解释**：
    节点IP。
    **取值范围**：
    不涉及。
  cluster_admin.[N].port
    string    **参数解释**：
    节点端口。
    **取值范围**：
    不涉及。
  cluster_admin.[N].node_type
    string    **参数解释**：
    节点主从角色。
    **取值范围**：
    master：主节点
    slave：从节点
    proxy：proxy节点
  cluster_admin.[N].max_memory
    string    **参数解释**：
    总内存，单位：MB。
    **取值范围**：
    不涉及。
  cluster_admin.[N].used_memory
    string    **参数解释**：
    已使用的内存，单位：MB。
    **取值范围**：
    不涉及。
  cluster_admin.[N].qps
    string    **参数解释**：
    每秒查询率。
    **取值范围**：
    不涉及。
  cluster_admin.[N].bandwidth.input
    string    上行带宽，单位kbit/s
  cluster_admin.[N].bandwidth.output
    string    下行带宽，单位kbit/s
  cluster_admin.[N].db_num
    string    **参数解释**：
    该实例的DB数量。
    **取值范围**：
    不涉及。
  cluster_admin.[N].dbs.db_idx
    string    **参数解释**：
    db索引值。
    **取值范围**：
    不涉及。
  cluster_admin.[N].dbs.keys
    string    **参数解释**：
    节点键数量。
    **取值范围**：
    不涉及。
  cluster_admin.[N].dbs.expires
    string    **参数解释**：
    节点过期键数量。
    **取值范围**：
    不涉及。
  cluster_admin.[N].dbs.avg_ttl
    string    **参数解释**：
    节点键的平均过期时间。
    **取值范围**：
    不涉及。
  cluster_admin.[N].relation_ip
    string    **参数解释**：
    关联IP。
    **取值范围**：
    不涉及。
  cluster_admin.[N].relation_port
    string    **参数解释**：
    关联端口。
    **取值范围**：
    不涉及。
  cluster_admin.[N].group_id
    string    **参数解释**：
    分片ID。
    **取值范围**：
    不涉及。
  cluster_admin.[N].status
    string    **参数解释**：
    节点状态。
    **取值范围**：
    不涉及。
  cluster_admin.[N].dims.dim_k
    string    **参数解释**：
    CES监控维度路由。
    **取值范围**：
    不涉及。
  cluster_admin.[N].dims.dim_v
    string    **参数解释**：
    CES监控维度ID。
    **取值范围**：
    不涉及。
  cluster_proxy.[N].node_id
    string    **参数解释**：
    节点ID。
    **取值范围**：
    不涉及。
  cluster_proxy.[N].node_name
    string    **参数解释**：
    节点名称。
    **取值范围**：
    不涉及。
  cluster_proxy.[N].ip
    string    **参数解释**：
    节点IP。
    **取值范围**：
    不涉及。
  cluster_proxy.[N].port
    string    **参数解释**：
    节点端口。
    **取值范围**：
    不涉及。
  cluster_proxy.[N].node_type
    string    **参数解释**：
    节点主从角色。
    **取值范围**：
    master：主节点
    slave：从节点
    proxy：proxy节点
  cluster_proxy.[N].max_memory
    string    **参数解释**：
    总内存，单位：MB。
    **取值范围**：
    不涉及。
  cluster_proxy.[N].used_memory
    string    **参数解释**：
    已使用的内存，单位：MB。
    **取值范围**：
    不涉及。
  cluster_proxy.[N].qps
    string    **参数解释**：
    每秒查询率。
    **取值范围**：
    不涉及。
  cluster_proxy.[N].bandwidth.input
    string    上行带宽，单位kbit/s
  cluster_proxy.[N].bandwidth.output
    string    下行带宽，单位kbit/s
  cluster_proxy.[N].db_num
    string    **参数解释**：
    该实例的DB数量。
    **取值范围**：
    不涉及。
  cluster_proxy.[N].dbs.db_idx
    string    **参数解释**：
    db索引值。
    **取值范围**：
    不涉及。
  cluster_proxy.[N].dbs.keys
    string    **参数解释**：
    节点键数量。
    **取值范围**：
    不涉及。
  cluster_proxy.[N].dbs.expires
    string    **参数解释**：
    节点过期键数量。
    **取值范围**：
    不涉及。
  cluster_proxy.[N].dbs.avg_ttl
    string    **参数解释**：
    节点键的平均过期时间。
    **取值范围**：
    不涉及。
  cluster_proxy.[N].relation_ip
    string    **参数解释**：
    关联IP。
    **取值范围**：
    不涉及。
  cluster_proxy.[N].relation_port
    string    **参数解释**：
    关联端口。
    **取值范围**：
    不涉及。
  cluster_proxy.[N].group_id
    string    **参数解释**：
    分片ID。
    **取值范围**：
    不涉及。
  cluster_proxy.[N].status
    string    **参数解释**：
    节点状态。
    **取值范围**：
    不涉及。
  cluster_proxy.[N].dims.dim_k
    string    **参数解释**：
    CES监控维度路由。
    **取值范围**：
    不涉及。
  cluster_proxy.[N].dims.dim_v
    string    **参数解释**：
    CES监控维度ID。
    **取值范围**：
    不涉及。
  master.[N].node_id
    string    **参数解释**：
    节点ID。
    **取值范围**：
    不涉及。
  master.[N].node_name
    string    **参数解释**：
    节点名称。
    **取值范围**：
    不涉及。
  master.[N].ip
    string    **参数解释**：
    节点IP。
    **取值范围**：
    不涉及。
  master.[N].port
    string    **参数解释**：
    节点端口。
    **取值范围**：
    不涉及。
  master.[N].node_type
    string    **参数解释**：
    节点主从角色。
    **取值范围**：
    master：主节点
    slave：从节点
    proxy：proxy节点
  master.[N].max_memory
    string    **参数解释**：
    总内存，单位：MB。
    **取值范围**：
    不涉及。
  master.[N].used_memory
    string    **参数解释**：
    已使用的内存，单位：MB。
    **取值范围**：
    不涉及。
  master.[N].qps
    string    **参数解释**：
    每秒查询率。
    **取值范围**：
    不涉及。
  master.[N].bandwidth.input
    string    上行带宽，单位kbit/s
  master.[N].bandwidth.output
    string    下行带宽，单位kbit/s
  master.[N].db_num
    string    **参数解释**：
    该实例的DB数量。
    **取值范围**：
    不涉及。
  master.[N].dbs.db_idx
    string    **参数解释**：
    db索引值。
    **取值范围**：
    不涉及。
  master.[N].dbs.keys
    string    **参数解释**：
    节点键数量。
    **取值范围**：
    不涉及。
  master.[N].dbs.expires
    string    **参数解释**：
    节点过期键数量。
    **取值范围**：
    不涉及。
  master.[N].dbs.avg_ttl
    string    **参数解释**：
    节点键的平均过期时间。
    **取值范围**：
    不涉及。
  master.[N].relation_ip
    string    **参数解释**：
    关联IP。
    **取值范围**：
    不涉及。
  master.[N].relation_port
    string    **参数解释**：
    关联端口。
    **取值范围**：
    不涉及。
  master.[N].group_id
    string    **参数解释**：
    分片ID。
    **取值范围**：
    不涉及。
  master.[N].status
    string    **参数解释**：
    节点状态。
    **取值范围**：
    不涉及。
  master.[N].dims.dim_k
    string    **参数解释**：
    CES监控维度路由。
    **取值范围**：
    不涉及。
  master.[N].dims.dim_v
    string    **参数解释**：
    CES监控维度ID。
    **取值范围**：
    不涉及。
  vpcendpoint.[N].node_id
    string    **参数解释**：
    节点ID。
    **取值范围**：
    不涉及。
  vpcendpoint.[N].node_name
    string    **参数解释**：
    节点名称。
    **取值范围**：
    不涉及。
  vpcendpoint.[N].ip
    string    **参数解释**：
    节点IP。
    **取值范围**：
    不涉及。
  vpcendpoint.[N].port
    string    **参数解释**：
    节点端口。
    **取值范围**：
    不涉及。
  vpcendpoint.[N].node_type
    string    **参数解释**：
    节点主从角色。
    **取值范围**：
    master：主节点
    slave：从节点
    proxy：proxy节点
  vpcendpoint.[N].max_memory
    string    **参数解释**：
    总内存，单位：MB。
    **取值范围**：
    不涉及。
  vpcendpoint.[N].used_memory
    string    **参数解释**：
    已使用的内存，单位：MB。
    **取值范围**：
    不涉及。
  vpcendpoint.[N].qps
    string    **参数解释**：
    每秒查询率。
    **取值范围**：
    不涉及。
  vpcendpoint.[N].bandwidth.input
    string    上行带宽，单位kbit/s
  vpcendpoint.[N].bandwidth.output
    string    下行带宽，单位kbit/s
  vpcendpoint.[N].db_num
    string    **参数解释**：
    该实例的DB数量。
    **取值范围**：
    不涉及。
  vpcendpoint.[N].dbs.db_idx
    string    **参数解释**：
    db索引值。
    **取值范围**：
    不涉及。
  vpcendpoint.[N].dbs.keys
    string    **参数解释**：
    节点键数量。
    **取值范围**：
    不涉及。
  vpcendpoint.[N].dbs.expires
    string    **参数解释**：
    节点过期键数量。
    **取值范围**：
    不涉及。
  vpcendpoint.[N].dbs.avg_ttl
    string    **参数解释**：
    节点键的平均过期时间。
    **取值范围**：
    不涉及。
  vpcendpoint.[N].relation_ip
    string    **参数解释**：
    关联IP。
    **取值范围**：
    不涉及。
  vpcendpoint.[N].relation_port
    string    **参数解释**：
    关联端口。
    **取值范围**：
    不涉及。
  vpcendpoint.[N].group_id
    string    **参数解释**：
    分片ID。
    **取值范围**：
    不涉及。
  vpcendpoint.[N].status
    string    **参数解释**：
    节点状态。
    **取值范围**：
    不涉及。
  vpcendpoint.[N].dims.dim_k
    string    **参数解释**：
    CES监控维度路由。
    **取值范围**：
    不涉及。
  vpcendpoint.[N].dims.dim_v
    string    **参数解释**：
    CES监控维度ID。
    **取值范围**：
    不涉及。
  elb.[N].node_id
    string    **参数解释**：
    节点ID。
    **取值范围**：
    不涉及。
  elb.[N].node_name
    string    **参数解释**：
    节点名称。
    **取值范围**：
    不涉及。
  elb.[N].ip
    string    **参数解释**：
    节点IP。
    **取值范围**：
    不涉及。
  elb.[N].port
    string    **参数解释**：
    节点端口。
    **取值范围**：
    不涉及。
  elb.[N].node_type
    string    **参数解释**：
    节点主从角色。
    **取值范围**：
    master：主节点
    slave：从节点
    proxy：proxy节点
  elb.[N].max_memory
    string    **参数解释**：
    总内存，单位：MB。
    **取值范围**：
    不涉及。
  elb.[N].used_memory
    string    **参数解释**：
    已使用的内存，单位：MB。
    **取值范围**：
    不涉及。
  elb.[N].qps
    string    **参数解释**：
    每秒查询率。
    **取值范围**：
    不涉及。
  elb.[N].bandwidth.input
    string    上行带宽，单位kbit/s
  elb.[N].bandwidth.output
    string    下行带宽，单位kbit/s
  elb.[N].db_num
    string    **参数解释**：
    该实例的DB数量。
    **取值范围**：
    不涉及。
  elb.[N].dbs.db_idx
    string    **参数解释**：
    db索引值。
    **取值范围**：
    不涉及。
  elb.[N].dbs.keys
    string    **参数解释**：
    节点键数量。
    **取值范围**：
    不涉及。
  elb.[N].dbs.expires
    string    **参数解释**：
    节点过期键数量。
    **取值范围**：
    不涉及。
  elb.[N].dbs.avg_ttl
    string    **参数解释**：
    节点键的平均过期时间。
    **取值范围**：
    不涉及。
  elb.[N].relation_ip
    string    **参数解释**：
    关联IP。
    **取值范围**：
    不涉及。
  elb.[N].relation_port
    string    **参数解释**：
    关联端口。
    **取值范围**：
    不涉及。
  elb.[N].group_id
    string    **参数解释**：
    分片ID。
    **取值范围**：
    不涉及。
  elb.[N].status
    string    **参数解释**：
    节点状态。
    **取值范围**：
    不涉及。
  elb.[N].dims.dim_k
    string    **参数解释**：
    CES监控维度路由。
    **取值范围**：
    不涉及。
  elb.[N].dims.dim_v
    string    **参数解释**：
    CES监控维度ID。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cluster_proxy": [
    {
      "bandwidth": null,
      "db_num": null,
      "dbs": null,
      "dims": {
        "dim_k": "dcs_instance_id",
        "dim_v": "3b76eb20-70cd-4083-be96-266a29de6e52"
      },
      "group_id": null,
      "ip": "192.168.60.32",
      "max_memory": null,
      "node_id": "ff80808188b4aeb60188b4b234ea0144",
      "node_name": "dcs-bare-vm-x86-cn-north-7c-1657002433-0",
      "node_type": "proxy",
      "port": "2892",
      "qps": null,
      "relation_ip": null,
      "relation_port": null,
      "status": "Active",
      "used_memory": null
    },
    {
      "bandwidth": null,
      "db_num": null,
      "dbs": null,
      "dims": {
        "dim_k": "dcs_instance_id",
        "dim_v": "3b76eb20-70cd-4083-be96-266a29de6e52"
      },
      "group_id": null,
      "ip": "192.168.5.105",
      "max_memory": null,
      "node_id": "ff80808188b4aeb60188b4b234ea0143",
      "node_name": "dcs-bare-vm-x86-cn-north-7c-1684760402-1",
      "node_type": "proxy",
      "port": "3048",
      "qps": null,
      "relation_ip": null,
      "relation_port": null,
      "status": "Active",
      "used_memory": null
    },
    {
      "bandwidth": null,
      "db_num": null,
      "dbs": null,
      "dims": {
        "dim_k": "dcs_instance_id",
        "dim_v": "3b76eb20-70cd-4083-be96-266a29de6e52"
      },
      "group_id": null,
      "ip": "192.168.53.35",
      "max_memory": null,
      "node_id": "ff80808188b4aeb60188b4b234ea0145",
      "node_name": "dcs-bare-vm-x86-cn-north-7c-1660116188-2",
      "node_type": "proxy",
      "port": "3834",
      "qps": null,
      "relation_ip": null,
      "relation_port": null,
      "status": "Active",
      "used_memory": null
    }
  ],
  "elb": [
    {
      "bandwidth": null,
      "db_num": null,
      "dbs": null,
      "dims": null,
      "group_id": null,
      "ip": "192.168.20.137",
      "max_memory": null,
      "node_id": "af04b606-241e-4099-8ae2-194e2b61ef63",
      "node_name": "",
      "node_type": "elb",
      "port": "6379",
      "qps": null,
      "relation_ip": null,
      "relation_port": null,
      "status": "Active",
      "used_memory": null
    }
  ],
  "redis_server": [
    {
      "bandwidth": {
        "input": "0.10",
        "output": "0.30"
      },
      "db_num": "0",
      "dbs": {
        "avg_ttl": "0",
        "db_idx": "0",
        "expires": "0",
        "keys": "0"
      },
      "dims": {
        "dim_k": "dcs_instance_id",
        "dim_v": "3b76eb20-70cd-4083-be96-266a29de6e52"
      },
      "group_id": null,
      "ip": "192.168.22.138",
      "max_memory": "1365",
      "node_id": "ff80808188b4aeb60188b4b234e4013d",
      "node_name": "dcs-bare-vm-x86-cn-north-7c-1684823334-0",
      "node_type": "master",
      "port": "2076",
      "qps": "4",
      "relation_ip": "192.168.60.32",
      "relation_port": "2984",
      "status": "Active",
      "used_memory": "3"
    },
    {
      "bandwidth": {
        "input": "0.20",
        "output": "3.31"
      },
      "db_num": "0",
      "dbs": {
        "avg_ttl": "0",
        "db_idx": "0",
        "expires": "0",
        "keys": "0"
      },
      "dims": {
        "dim_k": "dcs_instance_id",
        "dim_v": "3b76eb20-70cd-4083-be96-266a29de6e52"
      },
      "group_id": null,
      "ip": "192.168.33.181",
      "max_memory": "1365",
      "node_id": "ff80808188b4aeb60188b4b234ea0141",
      "node_name": "dcs-bare-vm-x86-cn-north-7c-1657800431-0",
      "node_type": "master",
      "port": "3694",
      "qps": "8",
      "relation_ip": "192.168.46.161",
      "relation_port": "3600",
      "status": "Active",
      "used_memory": "3"
    },
    {
      "bandwidth": {
        "input": "0.12",
        "output": "2.30"
      },
      "db_num": "0",
      "dbs": {
        "avg_ttl": "0",
        "db_idx": "0",
        "expires": "0",
        "keys": "0"
      },
      "dims": {
        "dim_k": "dcs_instance_id",
        "dim_v": "3b76eb20-70cd-4083-be96-266a29de6e52"
      },
      "group_id": null,
      "ip": "192.168.60.32",
      "max_memory": "1365",
      "node_id": "ff80808188b4aeb60188b4b234ea013f",
      "node_name": "dcs-bare-vm-x86-cn-north-7c-1657002433-0",
      "node_type": "master",
      "port": "2476",
      "qps": "3",
      "relation_ip": "192.168.53.35",
      "relation_port": "3704",
      "status": "Active",
      "used_memory": "3"
    }
  ],
  "vpcendpoint": [
    {
      "bandwidth": null,
      "db_num": null,
      "dbs": null,
      "dims": null,
      "group_id": null,
      "ip": "192.168.74.33",
      "max_memory": null,
      "node_id": "e50c0fda-1870-4bbc-ba4c-ace69504e305",
      "node_name": "",
      "node_type": "vpcendpoint",
      "port": "6379",
      "qps": null,
      "relation_ip": null,
      "relation_port": null,
      "status": "Active",
      "used_memory": null
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "111400063",
  "error_msg": "Invalid {0} parameter in the request."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
