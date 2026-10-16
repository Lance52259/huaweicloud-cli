# UpdateFlavorByType

修改集群规格。支持修改:
- ess： 数据节点。
- ess-cold: 冷数据节点。
- ess-client: Client节点。
- ess-master: Master节点。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/{{types}}/flavor`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定待更改规格的集群ID。
  --types
    required    string    path    指定待更改的集群节点类型。
    - ess：数据节点。
    - ess-cold：冷数据节点。
    - ess-client：Client节点。
    - ess-master：Master节点。
  --new_flavor_id
    required    string    body    变更后节点规格ID。 该参数通过[获取实例规格列表](ListFlavors.xml)接口获取，根据name属性所需要的规格，选择对应的flavor_id。 仅支持同一个Esasticsearch引擎版本下的节点规格变更。
  --cluster_load_check
    optional    boolean    body    是否需要检查集群负载，取值范围为true或false。默认开启校验。
  --is_auto_pay
    optional    integer    body    是否自动支付。下单订购后，是否自动从客户的华为云账户中支付，而不需要客户手动去进行支付。该参数适用于包周期集群。
    
    - 1: 是（会自动选择折扣和优惠券进行优惠，然后自动从客户华为云账户中支付），自动支付失败后会生成订单成功(该订单应付金额是优惠后金额)、但订单状态为“待支付”，等待客户手动支付(手动支付时，客户还可以修改系统自动选择的折扣和优惠券)。
    
    - 0: 否（需要客户手动去支付，客户可以选择折扣和优惠券）。默认值为“0”。
  --need_check_cluster_status
    optional    boolean    body    是否需要检查集群状态，取值范围为true或false。默认开启校验。
  --need_check_replica
    optional    boolean    body    是否需要检查副本，取值范围为true或false。默认开启校验。
    - true: 开启副本校验。
    - false: 忽略副本校验。
    
    >Master和Client节点不是数据节点，因此不需要进行副本校验。即使选择true，也不会进行副本校验。
  --operation_type
    optional    string    body    操作类型。
```

## 请求示例

1. 执行 `hcloud CSS UpdateFlavorByType/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSS UpdateFlavorByType/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cluster_load_check": true,
    "is_auto_pay": 1,
    "need_check_cluster_status": true,
    "need_check_replica": true,
    "new_flavor_id": "value",
    "operation_type": "value"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value",
    "types": "value"
  }
}
```

```bash
hcloud CSS UpdateFlavorByType/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  orderId
    string    **参数解释**：
    变更订单ID，仅包周期集群返回。
    **取值范围**：
    不涉及
  clusterId
    string    **参数解释**：
    集群ID，仅包周期集群返回。
    **取值范围**：
    不涉及
  changeMode
    integer    **参数解释**：
    变更模式，仅包周期集群返回。
    **取值范围**：
    - 10：升配。
    - 30：降配。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "changeMode": 0,
  "clusterId": "string",
  "orderId": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
