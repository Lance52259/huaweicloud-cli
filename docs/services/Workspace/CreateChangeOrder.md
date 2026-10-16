# CreateChangeOrder

变更规格、扩容磁盘。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/periodic/{{desktop_id}}/change/order`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --desktop_id
    required    string    path    桌面id。
  --type
    required    string    body    类型 resizeDesktops(变更规格)、expandVolumes(扩容磁盘)、meteredToPeriod(按需转包周期)。
  --enterprise_project_id
    optional    string    body    企业项目ID。
  --exclusive_lites_product_id
    optional    string    body    专享主机桌面数的productId，当是resizeExclusiveLites，必传。
  --expand_new_size
    optional    integer    body    扩容后云硬盘的总大小，当是expandVolumes，必传。范围10-32760，大小为10的倍数。
  --expand_volume_id
    optional    string    body    扩容的云硬盘的ID，当是expandVolumes，必传。
  --extend_param.is_auto_pay
    optional    string    body    是否自动付款。true:自动支付; false：不自动支付;默认false。
  --is_auto_renew
    optional    integer    body    是否自动续费
    *  按需转包周期场景支持自动续费；
    *  0：不自动续费，1：自动续费；
    *  默认值为0，表示不自动续费；
  --new_quantity
    optional    integer    body    专享主机变更桌面数后桌面路数的总大小，当是jobType是resizeExclusiveLites，必传。
  --period_num
    optional    integer    body    周期数；type为 meteredToPeriod 并且 is_subscribe == true 时不能为空。
  --period_type
    optional    integer    body    周期类型，2：包月；3：包年； type为 meteredToPeriod 并且 is_subscribe == true 时不能为空。
  --resize_product_id
    optional    string    body    变更后规格产品ID，当是resizeDesktops，必传。
```

## 请求示例

1. 执行 `hcloud Workspace CreateChangeOrder --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace CreateChangeOrder --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "enterprise_project_id": "value",
    "exclusive_lites_product_id": "value",
    "expand_new_size": 1,
    "expand_volume_id": "value",
    "extend_param": {
      "is_auto_pay": "value"
    },
    "is_auto_renew": 1,
    "new_quantity": 1,
    "period_num": 1,
    "period_type": 1,
    "resize_product_id": "value",
    "type": "value"
  },
  "path": {
    "desktop_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace CreateChangeOrder --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  order_id
    string    订单号，下单成功时返回订单ID。
  job_id
    string    任务id，下单成功时返回的任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "order_id": "CS2108102036B2CAI"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
