# CreateSubnetBandwidthChangeOrder

包周期云办公带宽变更下单。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/bandwidths/{{bandwidth_id}}/periodic/change/order`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --bandwidth_id
    required    string    path    云办公带宽id。
  --bandwidth_size
    required    string    body    变更云办公带宽的带宽大小。
  --bandwidth_name
    optional    string    body    云办公带宽名称。
  --enterprise_project_id
    optional    string    body    企业项目ID。
  --extend_param.is_auto_pay
    optional    string    body    是否自动付款。true:自动支付; false：不自动支付;默认false。
```

## 请求示例

1. 执行 `hcloud Workspace CreateSubnetBandwidthChangeOrder --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace CreateSubnetBandwidthChangeOrder --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bandwidth_name": "value",
    "bandwidth_size": "value",
    "enterprise_project_id": "value",
    "extend_param": {
      "is_auto_pay": "value"
    }
  },
  "path": {
    "bandwidth_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace CreateSubnetBandwidthChangeOrder --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  order_id
    string    订单号，下单成功时返回订单ID。
  job_id
    string    jobId。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "order_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
