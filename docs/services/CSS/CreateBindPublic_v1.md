# CreateBindPublic

该接口用于开启公网访问。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/public/open`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定开启公网访问的集群ID。
  --eip.band_width.size
    required    integer    body    带宽大小。单位：Mbit/s
  --is_auto_pay
    optional    integer    body    是否自动支付。下单订购后，是否自动从客户的华为云账户中支付，而不需要客户手动去进行支付。该参数适用于包周期集群。
    
    - 1: 是（会自动选择折扣和优惠券进行优惠，然后自动从客户华为云账户中支付），自动支付失败后会生成订单成功(该订单应付金额是优惠后金额)、但订单状态为“待支付”，等待客户手动支付(手动支付时，客户还可以修改系统自动选择的折扣和优惠券)。
    
    - 0: 否（需要客户手动去支付，客户可以选择折扣和优惠券）。默认值为“0”。
  --white_list
    optional    string    body    公网访问控制白名单。
```

## 请求示例

1. 执行 `hcloud CSS CreateBindPublic/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSS CreateBindPublic/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "eip": {
      "band_width": {
        "size": 1
      }
    },
    "is_auto_pay": 1,
    "white_list": "value"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CSS CreateBindPublic/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  action
    string    操作行为。固定为bindZone，表示绑定成功。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "action": "bindZone"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
