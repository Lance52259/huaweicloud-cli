# UpdateExtendInstanceStorage

该接口用于集群扩容不同类型实例的个数以及存储容量。已经存在独立Master、Client、冷数据节点的集群使用该接口扩容。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/role_extend`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定待扩容的集群ID。
  --grow.[N].disksize
    required    integer    body    扩容实例存储容量。集群原实例存储容量和扩容实例存储容量之和不能超过创建集群时对应默认实例存储容量上限。若无需扩容该参数将该参数设置为0即可。[当集群为包周期集群时不支持同时修改节点个数和磁盘容量。](tag: hc,tag: hws)
    
    单位：GB。
    
    - ess节点、ess-cold节点扩容步长为20。
    
    - ess-master节点、ess-client节点不允许扩容存储。
  --grow.[N].nodesize
    required    integer    body    扩容实例个数。集群已有实例个数和增加实例个数总和不能超过32。若无需扩容该参数将该参数设置为0即可。
  --grow.[N].type
    required    string    body    扩容实例类型。取值为ess、ess-master或ess-client，可以选择其中一个或多个之间的组合但不可以重复选择。
    
    ess-master、ess-client节点只支持增加实例个数。
  --is_auto_pay
    optional    integer    body    是否自动支付。下单订购后，是否自动从客户的华为云账户中支付，而不需要客户手动去进行支付。该参数适用于包周期集群。
    
    - 1:是（会自动选择折扣和优惠券进行优惠，然后自动从客户华为云账户中支付），自动支付失败后会生成订单成功(该订单应付金额是优惠后金额)、但订单状态为“待支付”，等待客户手动支付(手动支付时，客户还可以修改系统自动选择的折扣和优惠券)。
    
    - 0: 否（需要客户手动去支付，客户可以选择折扣和优惠券）。默认值为“0”。
```

## 请求示例

1. 执行 `hcloud CSS UpdateExtendInstanceStorage/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSS UpdateExtendInstanceStorage/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "grow": [
      {
        "disksize": 1,
        "nodesize": 1,
        "type": "value"
      }
    ],
    "is_auto_pay": 1
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CSS UpdateExtendInstanceStorage/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    集群ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "4f3deec3-efa8-4598-bf91-560aad1377a3"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
