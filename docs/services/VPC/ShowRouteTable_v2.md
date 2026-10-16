# ShowRouteTable

查询路由表详情

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/routetables/{{routetable_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --routetable_id
    required    string    path    路由表ID
```

## 请求示例

```bash
hcloud VPC ShowRouteTable/v2 --cli-profile=profileName --project_id=value --routetable_id=value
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
  "default": false,
  "description": "rtb",
  "id": "66df8c1f-d4f6-4a63-9abb-09701fe27b39",
  "name": "routetable",
  "routes": [
    {
      "destination": "100.64.0.0/10",
      "nexthop": "-",
      "system": false,
      "type": "local"
    },
    {
      "destination": "192.168.1.0/24",
      "nexthop": "-",
      "system": false,
      "type": "local"
    },
    {
      "destination": "192.168.0.0/24",
      "nexthop": "-",
      "system": false,
      "type": "local"
    },
    {
      "destination": "192.168.3.0/24",
      "nexthop": "7b201c9e-90bf-4309-8a1e-6d08ac0d1f18",
      "system": false,
      "type": "eni"
    }
  ],
  "subnets": [],
  "tenant_id": "26ae5181a416420998eb2093aaed84d9",
  "vpc_id": "545cc36a-453d-499d-9449-56925c5c86d7"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
