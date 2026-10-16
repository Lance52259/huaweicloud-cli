# ShowSkillOrderInfo

获取订单详情。

- 云服务：HiLens（HiLens）
- 接口版本：v3
- 请求方式：`GET /v1/{{project_id}}/skill-market/skill-order/{{order_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --order_id
    required    string    path    订单ID
```

## 请求示例

```bash
hcloud HiLens ShowSkillOrderInfo/v3 --cli-profile=profileName --project_id=value --order_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  expiration_stop_flag
    integer    技能是否支持永久使用标识。1标识支持，0为不支持
  package_order_id
    string    技能套餐包订单ID
  icon
    string    技能图标
  commission_flag
    integer    定制技能标识
  product_info.[N]
    array<string>    产品收费编码信息
  package_id
    string    套餐包ID
  measure_type
    string    计费类型，physical_src表示按物理量纲收费，比如包周期 ，src表示一次性收费
  update_time
    integer    更新时间
  channel_limit
    integer    通道数限制
  resource_step_size
    integer    步长
  cloud_service_type
    string    云服务编码
  developer_id
    string    开发者ID
  amount
    integer    订单数量
  format
    string    技能类型，文件类型file，镜像类型iamge
  resource_type
    string    资源类别
  expire_time
    integer    到期时间
  measure_unit
    string    计费单位 qps 表示按qps收费，road表示技能路数instance 表示按实例收费
  skill_chip
    string    芯片类别
  versions.[N]
    array<string>    技能版本列表
  skill_name
    string    技能名字
  skill_type
    string    技能类别
  used_amount
    integer    订单使用份数
  charge_model
    integer    计费模式
  resource_spec_code
    string    资源编码
  skill_id
    string    技能ID
  skill_platform
    string    技能支持的平台
  order_limit
    integer    订单购买限制
  order_id
    string    订单ID
  status
    integer    订单状态，0表示正常状态，1表示冻结状态，2表示受限状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "amount": 10,
  "channel_limit": 0,
  "charge_model": 0,
  "cloud_service_type": null,
  "commission_flag": 0,
  "developer_id": "07e463f65280d2d62f2ec010fcd10f1c",
  "expiration_stop_flag": null,
  "format": "image",
  "icon": null,
  "measure_type": "physical_src",
  "measure_unit": "road",
  "order_id": "149d60137d634a81b5a4c7033e38e04d",
  "order_limit": null,
  "package_id": null,
  "package_order_id": null,
  "product_info": [],
  "resource_spec_code": null,
  "resource_step_size": 1,
  "resource_type": null,
  "skill_chip": null,
  "skill_id": "26d00abae3a44c24a820ae9e92fe53c4",
  "skill_name": "skill-free",
  "skill_platform": null,
  "skill_type": null,
  "status": 0,
  "update_time": 1654569785847,
  "used_amount": 0,
  "versions": [
    "0.0.1"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
