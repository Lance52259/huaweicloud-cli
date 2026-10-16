# UpdateRouteTable

更新路由表，包括可以更新路由表的名称，描述，以及新增、更新、删除路由条目

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`PUT /v1/{{project_id}}/routetables/{{routetable_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --routetable_id
    required    string    path    路由表ID
  --routetable.description
    optional    string    body    功能说明：路由表描述信息
    
    取值范围：0-255个字符，不能包含“<”和“>”
  --routetable.name
    optional    string    body    功能说明：路由表名称
    
    取值范围：0-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  --routetable.routes.add.[N].description
    optional    string    body    功能说明：路由的描述信息
    取值范围：0-255个字符，不能包含“<”和“>”
  --routetable.routes.add.[N].destination
    optional    string    body    功能说明：路由目的网段
    约束：合法的CIDR格式
  --routetable.routes.add.[N].nexthop
    optional    string    body    功能说明：路由下一跳对象的ID。
    取值范围：
    当type为ecs时，传入ecs实例ID；
    当type为eni时，取值为从网卡ID；
    当type为vip时，取值为vip对应的IP地址；
    当type为nat时，取值为nat实例对应的ID；
    当type为peering时，取值为peering对应实例ID；
    当type为vpn时，取值为vpn实例ID；
    当type为dc时，取值为dc实例ID;
    当type为cc时，取值为cc的实例ID；
    当type为egw时，取值为vpc终端节点的实例ID；
    当type为er时，取值为企业路由器的实例ID；
    当type为subeni时，取值为辅助弹性网卡的实例ID。
  --routetable.routes.add.[N].type
    optional    string    body    功能说明：路由的类型
    取值范围：
    ecs：弹性云服务器
    eni：网卡
    vip：虚拟IP
    nat：NAT网关
    peering：对等连接
    vpn：虚拟专用网络
    dc：云专线
    cc：云连接
    egw：VPC终端节点
    er：企业路由器
    subeni：辅助弹性网卡
    local：保留网段，用户下发路由的目的网段不能和local类型路由的目的网段有重叠
  --routetable.routes.del.[N].description
    optional    string    body    功能说明：路由的描述信息
    取值范围：0-255个字符，不能包含“<”和“>”
  --routetable.routes.del.[N].destination
    optional    string    body    功能说明：路由目的网段
    约束：合法的CIDR格式
  --routetable.routes.del.[N].nexthop
    optional    string    body    功能说明：路由下一跳对象的ID
    取值范围：
    当type为ecs时，传入ecs实例ID；
    当type为eni时，取值为从网卡ID；
    当type为vip时，取值为vip对应的IP地址；
    当type为nat时，取值为nat实例对应的ID；
    当type为peering时，取值为peering对应实例ID；
    当type为vpn时，取值为vpn实例ID；
    当type为dc时，取值为dc实例ID;
    当type为cc时，取值为cc的实例ID；
    当type为egw时，取值为vpc终端节点的实例ID；
    当type为er时，取值为企业路由器的实例ID；
    当type为subeni时，取值为辅助弹性网卡的实例ID。
  --routetable.routes.del.[N].type
    optional    string    body    功能说明：路由的类型
    取值范围：
    ecs：弹性云服务器
    eni：网卡
    vip：虚拟IP
    nat：NAT网关
    peering：对等连接
    vpn：虚拟专用网络
    dc：云专线
    cc：云连接
    egw：VPC终端节点
    er：企业路由器
    subeni：辅助弹性网卡
    local：保留网段，用户下发路由的目的网段不能和local类型路由的目的网段有重叠
  --routetable.routes.mod.[N].description
    optional    string    body    功能说明：路由的描述信息
    取值范围：0-255个字符，不能包含“<”和“>”
  --routetable.routes.mod.[N].destination
    optional    string    body    功能说明：路由目的网段
    约束：合法的CIDR格式
  --routetable.routes.mod.[N].nexthop
    optional    string    body    功能说明：路由下一跳对象的ID
    取值范围：
    当type为ecs时，传入ecs实例ID；
    当type为eni时，取值为从网卡ID；
    当type为vip时，取值为vip对应的IP地址；
    当type为nat时，取值为nat实例对应的ID；
    当type为peering时，取值为peering对应实例ID；
    当type为vpn时，取值为vpn实例ID；
    当type为dc时，取值为dc实例ID;
    当type为cc时，取值为cc的实例ID；
    当type为egw时，取值为vpc终端节点的实例ID；
    当type为er时，取值为企业路由器的实例ID；
    当type为subeni时，取值为辅助弹性网卡的实例ID。
  --routetable.routes.mod.[N].type
    optional    string    body    功能说明：路由的类型
    取值范围：
    ecs：弹性云服务器
    eni：网卡
    vip：虚拟IP
    nat：NAT网关
    peering：对等连接
    vpn：虚拟专用网络
    dc：云专线
    cc：云连接
    egw：VPC终端节点
    er：企业路由器
    subeni：辅助弹性网卡
    local：保留网段，用户下发路由的目的网段不能和local类型路由的目的网段有重叠
```

## 请求示例

1. 执行 `hcloud VPC UpdateRouteTable/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC UpdateRouteTable/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "routetable": {
      "description": "value",
      "name": "value",
      "routes": {
        "add": [
          {
            "description": "value",
            "destination": "value",
            "nexthop": "value",
            "type": "value"
          }
        ],
        "del": [
          {
            "description": "value",
            "destination": "value",
            "nexthop": "value",
            "type": "value"
          }
        ],
        "mod": [
          {
            "description": "value",
            "destination": "value",
            "nexthop": "value",
            "type": "value"
          }
        ]
      }
    }
  },
  "path": {
    "project_id": "value",
    "routetable_id": "value"
  }
}
```

```bash
hcloud VPC UpdateRouteTable/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  routetable.id
    string    功能说明：路由表ID
    
    取值范围：标准UUID
  routetable.name
    string    功能说明：路由表名称
    
    取值范围：0-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  routetable.default
    boolean    功能说明：是否为默认路由表
    
    取值范围：true表示默认路由表；false表示自定义路由表
  routetable.routes.[N].type
    string    功能说明：路由的类型。
    取值范围：
    ecs：弹性云服务器
    eni：网卡
    vip：虚拟IP
    nat：NAT网关
    peering：对等连接
    vpn：虚拟专用网络
    dc：云专线
    cc：云连接
    egw：VPC终端节点
    er：企业路由器
    subeni：辅助弹性网卡
    local：保留网段，用户下发路由的目的网段不能和local类型路由的目的网段有重叠
  routetable.routes.[N].destination
    string    功能说明：路由目的网段
    约束：合法的CIDR格式
  routetable.routes.[N].nexthop
    string    功能说明：路由下一跳对象的ID。
    取值范围：
    当type为ecs时，传入ecs实例ID；
    当type为eni时，取值为从网卡ID；
    当type为vip时，取值为vip对应的IP地址；
    当type为nat时，取值为nat实例对应的ID；
    当type为peering时，取值为peering对应实例ID；
    当type为vpn时，取值为vpn实例ID；
    当type为dc时，取值为dc实例ID;
    当type为cc时，取值为cc的实例ID；
    当type为egw时，取值为vpc终端节点的实例ID；
    当type为er时，取值为企业路由器的实例ID；
    当type为subeni时，取值为辅助弹性网卡的实例ID。
  routetable.routes.[N].description
    string    功能说明：路由的描述信息
    取值范围：0-255个字符，不能包含“<”和“>”
  routetable.subnets.[N].id
    string    路由表关联的子网ID
  routetable.tenant_id
    string    项目ID
  routetable.vpc_id
    string    路由表所在的虚拟私有云ID
  routetable.description
    string    功能说明：路由表描述信息
    
    取值范围：0-255个字符，不能包含“<”和“>”
  routetable.created_at
    string    功能说明：资源创建UTC时间
    格式：yyyy-MM-ddTHH:mm:ss
  routetable.updated_at
    string    功能说明：资源更新UTC时间
    格式：yyyy-MM-ddTHH:mm:ss
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "routetable": {
    "default": false,
    "description": "abc",
    "id": "3d42a0d4-a980-4613-ae76-a2cddecff054",
    "name": "routertable-789",
    "routes": [
      {
        "description": "abc",
        "destination": "10.10.10.0/24",
        "nexthop": "7c50463d-d36c-4417-aa85-cc11fa10f341",
        "type": "ecs"
      }
    ],
    "subnets": [
      {
        "id": "8d4ce32f-d68a-4c4c-9f18-c68d8a5c7f2f"
      }
    ],
    "tenant_id": "6fbe9263116a4b68818cf1edce16bc4f",
    "vpc_id": "ab78be2d-782f-42a5-aa72-35879f6890ff"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
