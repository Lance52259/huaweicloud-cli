# StartKibanaPublic

该接口用于开启Kibana公网访问。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/publickibana/open`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定待开启kibana公网访问的集群ID。
  --eip_size
    required    integer    body    带宽。单位：Mbit/s
  --elb_white_list.enable_white_list
    optional    boolean    body    是否开启白名单。
    - true: 开启白名单。
    - false: 关闭白名单。
  --elb_white_list.white_list
    optional    string    body    白名单。
  --is_auto_pay
    optional    integer    body    是否自动支付。下单订购后，是否自动从客户的华为云账户中支付，而不需要客户手动去进行支付。该参数适用于包周期集群。
    
    - 1: 是（会自动选择折扣和优惠券进行优惠，然后自动从客户华为云账户中支付），自动支付失败后会生成订单成功(该订单应付金额是优惠后金额)、但订单状态为“待支付”，等待客户手动支付(手动支付时，客户还可以修改系统自动选择的折扣和优惠券)。
    - 0: 否（需要客户手动去支付，客户可以选择折扣和优惠券）。默认值为“0”。
```

## 请求示例

1. 执行 `hcloud CSS StartKibanaPublic/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSS StartKibanaPublic/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "eip_size": 1,
    "elb_white_list": {
      "enable_white_list": true,
      "white_list": "value"
    },
    "is_auto_pay": 1
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CSS StartKibanaPublic/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
