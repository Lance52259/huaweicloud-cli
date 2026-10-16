# ChangeServerChargeMode

更换云服务器的计费模式

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/cloudservers/actions/change-charge-mode`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --charge_mode
    required    string    body    更换后的计费模式：prePaid包周期计费模式
  --server_ids.[N]
    required    array<string>    body    云服务器ID列表
  --dry_run
    optional    boolean    body    是否预先校验此次请求。
    true: 发送检查请求，不触发真正的计费转换操作
    false: 发送正常请求，触发计费转换操作。
    默认值为false
  --prepaid_options.auto_pay
    optional    boolean    body    是否自动支付。
    true：自动支付，需要确保账户余额充足，如果余额不足则会生成异常订单，只能作废此订单
    false：只生成订单不扣费
    默认值为false
  --prepaid_options.auto_renew
    optional    boolean    body    是否自动续费。默认值：false
  --prepaid_options.include_data_disks
    optional    boolean    body    是否连同支持的按需数据盘一起转为包周期。
    当参数为true，包括按需非共享的数据盘，不包括共享云硬盘，DSS和DESS硬盘
    默认值为false
  --prepaid_options.include_publicips
    optional    boolean    body    是否连同弹性公网IP一起转为包周期
    只有“独享”、“按带宽计费”的弹性公网IP才可以转换为包周期计费模式
    默认值为false
  --prepaid_options.period_num
    optional    string    body    订购周期的周期数。
    取值范围：
    period_type=month时，取值范围为[1,9]。
    period_type=year时，取值范围为[1,3]。
  --prepaid_options.period_type
    optional    string    body    订购周期类型，取值范围：
    month-月
    year-年
```

## 请求示例

1. 执行 `hcloud ECS ChangeServerChargeMode --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ECS ChangeServerChargeMode --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "charge_mode": "value",
    "dry_run": true,
    "prepaid_options": {
      "auto_pay": true,
      "auto_renew": true,
      "include_data_disks": true,
      "include_publicips": true,
      "period_num": "value",
      "period_type": "value"
    },
    "server_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ECS ChangeServerChargeMode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  order_id
    string    按需转包提交后返回的订单ID，用户可以使用该ID对订单结果进行查询。
  job_id
    string    提交任务成功后返回的任务ID，用户可以使用该ID对任务执行情况进行查询。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "order_id": "CS2209141549862WI"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
