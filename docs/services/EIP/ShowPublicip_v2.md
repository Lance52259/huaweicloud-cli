# ShowPublicip

查询指定的弹性公网IP。

- 云服务：EIP（EIP）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/publicips/{{publicip_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --publicip_id
    required    string    path    弹性公网IP唯一标识
```

## 请求示例

```bash
hcloud EIP ShowPublicip/v2 --cli-profile=profileName --project_id=value --publicip_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  publicip.bandwidth_id
    string    弹性公网IP对应带宽ID
  publicip.bandwidth_name
    string    带宽名称
  publicip.bandwidth_share_type
    string    表示共享带宽或者独享带宽
     取值范围：PER，WHOLE。
     WHOLE表示共享带宽
     PER表示独享带宽
     约束：其中IPv6暂不支持WHOLE类型带宽。
  publicip.bandwidth_size
    integer    带宽大小，单位为Mbit/s。
  publicip.create_time
    string    弹性公网IP申请时间（UTC）
  publicip.enterprise_project_id
    string    企业项目ID。最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。
     创建弹性公网IP时，给弹性公网IP绑定企业项目ID。
  publicip.id
    string    弹性公网IP唯一标识
  publicip.port_id
    string    功能说明：端口id。
     约束：只有绑定了的弹性公网IP查询才会返回该参数
  publicip.private_ip_address
    string    功能说明：绑定弹性公网IP的私有IP地址
     约束：只有绑定了的弹性公网IP查询才会返回该参数
  publicip.profile.order_id
    string    订单的id
  publicip.profile.product_id
    string    产品的id
  publicip.profile.region_id
    string    region的id
  publicip.profile.user_id
    string    用户的id
  publicip.public_ip_address
    string    IPv4时是申请到的弹性公网IP地址，IPv6时是IPv6地址对应的IPv4地址
  publicip.tags.[N]
    array<string>    - 功能说明："公网EIP标签"
  publicip.status
    string    功能说明：弹性公网IP的状态
     取值范围：冻结FREEZED，绑定失败BIND_ERROR，绑定中BINDING，释放中PENDING_DELETE， 创建中PENDING_CREATE，创建中NOTIFYING，释放中NOTIFY_DELETE，更新中PENDING_UPDATE， 未绑定DOWN ，绑定ACTIVE，绑定ELB，绑定VPN，失败ERROR。
  publicip.tenant_id
    string    项目ID
  publicip.type
    string    弹性公网IP的类型
  publicip.public_ipv6_address
    string    IPv4时无此字段，IPv6时为申请到的弹性公网IP地址
  publicip.ip_version
    integer    IP版本信息，取值范围是4和6
     4：表示IPv4
     6：表示IPv6
  publicip.public_border_group
    string    功能说明：表示中心站点资源或者边缘站点资源
    取值范围： center、边缘站点名称
    约束：publicip只能绑定该字段相同的资源
  publicip.allow_share_bandwidth_types.[N]
    array<string>    功能说明：表示此publicip可以加入的共享带宽类型列表，如果为空列表，则表示该
              publicip不能加入任何共享带宽
    约束：publicip只能加入到有该带宽类型的共享带宽中
  publicip.alias
    string    功能说明：弹性公网IP名称
    取值范围：1-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "publicip": {
    "allow_share_bandwidth_types": [
      "share"
    ],
    "bandwidth_id": "49c8825b-bed9-46ff-9416-704b96d876a2",
    "bandwidth_name": "bandwidth-test",
    "bandwidth_share_type": "PER",
    "bandwidth_size": 10,
    "create_time": "2015-07-16 04:32:50",
    "enterprise_project_id": "b261ac1f-2489-4bc7-b31b-c33c3346a439",
    "id": "2ec9b78d-9368-46f3-8f29-d1a95622a568",
    "ip_version": 4,
    "port_id": "4977b983-cd4f-4ecc-93a1-cb52d848a9b3",
    "private_ip_address": "192.168.10.5",
    "profile": {
      "order_id": "xxxxxxxxx",
      "product_id": "00301-48027-0--0",
      "region_id": "xxx",
      "user_id": "35f2b308f5d64441a6fa7999fbcd4321"
    },
    "public_border_group": "center",
    "public_ip_address": "161.xx.xx.12",
    "status": "ACTIVE",
    "tenant_id": "8b7e35ad379141fc9df3e178bd64f55c",
    "type": "5_bgp"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
