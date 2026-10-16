# UpdateOndemandClusterToPeriod

该接口用于按需集群转包周期集群。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/cluster/{{cluster_id}}/period`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定待转包周期的集群ID。
  --period_num
    required    integer    body    订购周期数。
    - 若选择包月（参数范围：1-9）。
    - 若选择包年（参数范围：1-3）。
  --period_type
    required    integer    body    订购周期类型。
    - 2: 包月。
    - 3: 包年。
  --console_url
    optional    string    body    云服务ConsoleURL。 订购订单支付完成后，客户可以通过此URL跳转到云服务Console页面查看信息。（仅手动支付时涉及）。
  --is_auto_pay
    optional    integer    body    是否自动支付。下单订购后，是否自动从客户的华为云账户中支付，而不需要客户手动去进行支付。该参数适用于包周期集群。
    
    - 1: 是（会自动选择折扣和优惠券进行优惠，然后自动从客户华为云账户中支付），自动支付失败后会生成订单成功(该订单应付金额是优惠后金额)、但订单状态为“待支付”，等待客户手动支付(手动支付时，客户还可以修改系统自动选择的折扣和优惠券)。
    
    - 0: 否（需要客户手动去支付，客户可以选择折扣和优惠券）。默认值为“0”。
  --is_auto_renew
    optional    integer    body    是否自动续订，为空时表示不自动续订
    - 1: 自动续订。
    - 0: 不自动续订（默认）。
```

## 请求示例

1. 执行 `hcloud CSS UpdateOndemandClusterToPeriod/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSS UpdateOndemandClusterToPeriod/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "console_url": "value",
    "is_auto_pay": 1,
    "is_auto_renew": 1,
    "period_num": 1,
    "period_type": 1
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CSS UpdateOndemandClusterToPeriod/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  orderId
    string    订单ID（此订单类型为“新购”）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "orderId": "CS2112281600EBHKR"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
