# ResizeInstance

用户可以为状态为“运行中”的DCS缓存实例进行规格变更，当前仅能支持按需实例的同副本或分片数量的实例规格变更。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/instances/{{instance_id}}/resize`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --new_capacity
    required    integer    body    新的缓存实例规格，单位：GB。
    Redis4.0版本及以上：单机和主备类型实例取值：0.125、0.25、0.5、1、2、4、8、16、32、64。Cluster集群实例规格支持24、32、48、64、96、128、192、256、384、512、768、1024。
    Memcached：单机和主备类型实例取值：2、4、8、16、32、64。
  --spec_code
    required    string    body    产品规格编码。具体查询方法如下：
    
    - 方法一：查询产品介绍中的[实例规格](https://support.huaweicloud.com/productdesc-dcs/dcs-pd-0522002.html)
    - 方法二：登录分布式缓存的控制台界面，点击购买缓存实例，查找对应的实例规格名称
    - 方法三：调用[查询产品规格](https://support.huaweicloud.com/api-dcs/ListFlavors.html)接口查询。
  --available_zones.[N]
    optional    array<string>    body    Redis 4.0或者5.0主备实例进行添加副本时必选，指定每个副本所在的可用区Code，使用前需要先确认该可用区资源是否售罄。
    
    具体查询方法，请参考[查询可用区信息](https://support.huaweicloud.com/api-dcs/ListAvailableZones.html)
  --bss_param.is_auto_pay
    optional    string    body    功能说明：下单订购后，是否自动从客户的账户中支付；默认是“不自动支付” 。
    
    取值范围：
    - true：是（自动支付，从账户余额自动扣费）
    - false：否（默认值，只提交订单不支付，需要客户手动去支付）
    
    约束：
    自动支付时，只能使用账户的现金支付；如果要使用代金券，请选择不自动支付，然后在用户费用中心，选择代金券支付。
    
    **如果没有设置成自动支付，即设置为false时，在创建实例之后，实例状态为“支付中”，用户必须在“费用中心 > 我的订单”，完成订单支付，否则订单一直在支付中，实例没有创建成功**。
  --change_type
    optional    string    body    变更类型，Redis 4.0或者5.0实例进行副本数变更时必选。
    - createReplication: 添加副本
    - deleteReplication: 删除副本
    - addSharding: 添加分片
    - instanceType: 实例类型变更[，目前仅支持Redis 4.0/5.0/6.0实例中的主备实例/读写分离实例变更为proxy集群实例、proxy集群实例变更为主备实例/读写分离实例](tag:hws,hws_hk,hws_eu,ctc,sbc,hk_sbc,g42,hk_g42,otc)。
  --execute_immediately
    optional    boolean    body    是否立即变更。默认值为true。
    - true: 立即变更
    - false: 可维护时间窗内进行变更
  --node_list.[N]
    optional    array<string>    body    Redis 4.0或者5.0主备实例进行删除副本时必选，指定需要删除的节点ID，目前仅支持一次删除一个副本。
    
    节点ID查询方法，请参考[查询分片信息](https://support.huaweicloud.com/api-dcs/ListGroupReplicationInfo.html)
  --reserved_ip.[N]
    optional    array<string>    body    需要保留的节点ip。cluster集群缩容时需要填写，不填写时系统将随机删除多余的分片
```

## 请求示例

1. 执行 `hcloud DCS ResizeInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCS ResizeInstance --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "available_zones": [
      {}
    ],
    "bss_param": {
      "is_auto_pay": "value"
    },
    "change_type": "value",
    "execute_immediately": true,
    "new_capacity": 1,
    "node_list": [
      {}
    ],
    "reserved_ip": [
      {}
    ],
    "spec_code": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DCS ResizeInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
