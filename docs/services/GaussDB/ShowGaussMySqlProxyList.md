# ShowGaussMySqlProxyList

查询数据库代理信息列表。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/proxies`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --instance_id
    required    string    path    实例ID。
  --limit
    optional    integer    query    查询记录数。默认为10，不能为负数，最小值为1，最大值为100。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
```

## 请求示例

1. 执行 `hcloud GaussDB ShowGaussMySqlProxyList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ShowGaussMySqlProxyList --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud GaussDB ShowGaussMySqlProxyList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  proxy_list.[N].proxy.pool_id
    string    Proxy实例ID。
  proxy_list.[N].proxy.status
    string    Proxy实例开启状态。
    
    取值:
    - “ACTIVE”，表示数据库代理正常；
    - “FAILED”，表示数据库代理创建失败；
    - “DELETED”，表示数据库代理已删除；
    - “ABNORMAL”，表示数据库代理异常；
    - “ENABLING PROXY”，表示数据库代理正在开启；
    - “DISABLING PROXY”，表示数据库代理正在关闭；
    - “ADDING PROXY NODE”，表示数据库代理正在扩容；
    - “DELETING READ REPLICAS FROM PROXY”，表示数据库代理正在移除只读节点；
    - “ADDING READ REPLICAS TO PROXY”，表示数据库代理正在添加只读节点；
    - “CHANGING WEIGHTS”，表示数据库代理正在修改只读节点权重。
  proxy_list.[N].proxy.address
    string    Proxy读写分离地址。
  proxy_list.[N].proxy.port
    integer    Proxy端口信息。
  proxy_list.[N].proxy.pool_status
    string    Proxy实例状态。
    
    取值范围：
    - ACTIVE，表示数据库代理正常
    - ABNORMAL，表示数据库代理异常
    - FAILED，表示数据库代理创建失败
    - DELETED，表示数据库代理已删除
  proxy_list.[N].proxy.delay_threshold_in_seconds
    integer    延时阈值，单位：秒。
  proxy_list.[N].proxy.elb_vip
    string    Elb模式的虚拟ip信息。
  proxy_list.[N].proxy.eip
    string    弹性公网IP信息。
  proxy_list.[N].proxy.vcpus
    string    Proxy实例规格的CPU数量。
  proxy_list.[N].proxy.ram
    string    Proxy实例规格的内存数量。
  proxy_list.[N].proxy.node_num
    integer    Proxy节点个数。
  proxy_list.[N].proxy.type
    string    **参数解释**：
    
    数据库代理读写模式。
    
    **取值范围**：
    
    - readwrite：读写模式
    - readonly：只读模式
  proxy_list.[N].proxy.created_at
    string    数据库代理创建时间。
  proxy_list.[N].proxy.updated_at
    string    数据库代更新时间。
  proxy_list.[N].proxy.support_ap_node
    boolean    是否支持HTAP节点。
  proxy_list.[N].proxy.mode
    string    Proxy主备模式，取值范围：Cluster。
  proxy_list.[N].proxy.nodes.[N].id
    string    Proxy节点ID。
  proxy_list.[N].proxy.nodes.[N].status
    string    Proxy节点状态。
    
    取值范围：
    - ACTIVE，表示节点正常
    - ABNORMAL，表示节点异常
    - FAILED，表示节点失败
    - DELETED，表示节点已删除
  proxy_list.[N].proxy.nodes.[N].name
    string    Proxy节点名称。
  proxy_list.[N].proxy.nodes.[N].role
    string    Proxy节点角色：master和slave。
  proxy_list.[N].proxy.nodes.[N].az_code
    string    可用区。
  proxy_list.[N].proxy.nodes.[N].frozen_flag
    integer    Proxy节点是否被冻结。
    
    取值范围：
    - 0-未冻结
    - 1-冻结
    - 2-冻结删除
  proxy_list.[N].proxy.flavor_ref
    string    Proxy规格信息。
  proxy_list.[N].proxy.name
    string    Proxy实例名称。
  proxy_list.[N].proxy.transaction_split
    string    Proxy事务拆分开关状态【ON/OFF】。
  proxy_list.[N].proxy.connection_pool_type
    string    连接池类型。
    
    取值范围:
    - CLOSED: 关闭连接池。
    - SESSION: 开启会话级连接池。
  proxy_list.[N].proxy.switch_connection_pool_type_enabled
    boolean    数据库代理版本是否支持会话级连接池。
    
    取值范围:
    - true: 支持。
    - false: 不支持。
  proxy_list.[N].proxy.route_mode
    integer    数据库代理路由模式，默认为权重负载模式。
    
    取值范围:
    - 0，表示权重负载模式;
    - 1，表示负载均衡模式（数据库主节点不接受读请求）；
    - 2，表示负载均衡模式（数据库主节点接受读请求）。
  proxy_list.[N].proxy.balance_route_mode_enabled
    boolean    数据库代理版本是否支持负载均衡模式。
    
    取值范围:
    - true 支持;
    - false 不支持。
  proxy_list.[N].proxy.consistence_mode
    string    一致性模式。默认值为空，此时以会话一致性参数session_consistence为准。
    - session: 会话一致性。
    - global: 全局一致性。
    - eventual: 最终一致性。
  proxy_list.[N].proxy.subnet_id
    string    数据库代理所属的子网ID。
  proxy_list.[N].proxy.ssl_option
    string    SSL数据加密开关设置。
    
    取值范围：
    - true: 开启SSL数据加密。
    - false: 关闭SSL数据加密。
  proxy_list.[N].proxy.new_node_auto_add_status
    string    新增节点是否自动加入该Proxy。
    
    取值范围：
    - ON：自动加入。
    - OFF：不自动加入。
  proxy_list.[N].proxy.new_node_weight
    integer    新增节点的读权重。
  proxy_list.[N].master_node.id
    string    节点ID。
  proxy_list.[N].master_node.instance_id
    string    实例ID。
  proxy_list.[N].master_node.status
    string    节点状态。
  proxy_list.[N].master_node.name
    string    节点名称。
  proxy_list.[N].master_node.weight
    integer    节点读写分离读权重。
  proxy_list.[N].master_node.availability_zone.[N].code
    string    可用区编码。
  proxy_list.[N].master_node.availability_zone.[N].description
    string    可用区描述。
  proxy_list.[N].readonly_nodes.[N].id
    string    节点ID。
  proxy_list.[N].readonly_nodes.[N].instance_id
    string    实例ID。
  proxy_list.[N].readonly_nodes.[N].status
    string    节点状态。
  proxy_list.[N].readonly_nodes.[N].name
    string    节点名称。
  proxy_list.[N].readonly_nodes.[N].weight
    integer    节点读写分离读权重。
  proxy_list.[N].readonly_nodes.[N].availability_zone.[N].code
    string    可用区编码。
  proxy_list.[N].readonly_nodes.[N].availability_zone.[N].description
    string    可用区描述。
  proxy_list.[N].htap_nodes.[N].id
    string    节点ID。
  proxy_list.[N].htap_nodes.[N].instance_id
    string    实例ID。
  proxy_list.[N].htap_nodes.[N].status
    string    节点状态。
  proxy_list.[N].htap_nodes.[N].name
    string    节点名称。
  proxy_list.[N].htap_nodes.[N].weight
    integer    节点读写分离读权重。
  proxy_list.[N].htap_nodes.[N].availability_zone.[N].code
    string    可用区编码。
  proxy_list.[N].htap_nodes.[N].availability_zone.[N].description
    string    可用区描述。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "proxy_list": [
    {
      "htap_nodes": {
        "availability_zone": [
          {
            "code": "az1",
            "description": "可用区1"
          }
        ],
        "id": "d23535333138462880bfa1838fdfced2no17",
        "instance_id": "517ea793ab91438cbfcd9c4b1c958b1ein17",
        "name": "taurus_mysql80_x86-ondemand-2-1U4G_1_202103070251274842281_node03",
        "status": "ACTIVE",
        "weight": 100
      },
      "master_node": {
        "availability_zone": [
          {
            "code": "az1",
            "description": "可用区1"
          }
        ],
        "id": "c01a5645eb2c4fb6a9373542f5366e50no07",
        "instance_id": "7a871d6d494e4327ad2e326afb591108in07",
        "name": "taurus_mysql80_x86-ondemand-2-1U4G_1_202103070251274842281_node01",
        "status": "ACTIVE",
        "weight": 0
      },
      "proxy": {
        "address": "192.168.125.69",
        "balance_route_mode_enabled": true,
        "connection_pool_type": "SESSION",
        "consistence_mode": "session",
        "created": "2022-07-14T16:26:58+0800",
        "delay_threshold_in_seconds": 30,
        "eip": "192.168.125.50",
        "elb_vip": "192.168.125.60",
        "mode": "Cluster",
        "name": "proxy-name",
        "new_node_auto_add_status": "ON",
        "new_node_weight": 100,
        "node_num": 2,
        "nodes": [
          {
            "az_code": "az1xahz",
            "frozen_flag": 0,
            "id": "db53a238a02240c49365e72e284a4890pn01",
            "name": "PROXY-2e7cf21d14794bafab623a334efd9ad8po01_0",
            "role": "master",
            "status": "ACTIVE"
          }
        ],
        "pool_id": "2e7cf21d14794bafab623a334efd9ad8po01",
        "pool_status": "ACTIVE",
        "port": 3306,
        "ram": 8,
        "route_mode": 1,
        "status": "ACTIVE",
        "subnet_id": "6991d82d-9166-4aff-a1fa-d2a8748b7084",
        "support_ap_node": "false;",
        "switch_connection_pool_type_enabled": true,
        "transaction_split": "OFF",
        "type": "readwrite",
        "updated": "2022-07-18T09:24:18+0800",
        "vcpus": 4
      },
      "readonly_nodes": {
        "availability_zone": [
          {
            "code": "az1",
            "description": "可用区1"
          }
        ],
        "id": "d23535333138462880bfa1838fdfced2no07",
        "instance_id": "7a871d6d494e4327ad2e326afb591108in07",
        "name": "taurus_mysql80_x86-ondemand-2-1U4G_1_202103070251274842281_node02",
        "status": "ACTIVE",
        "weight": 100
      }
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
