# ChangeInstanceChargeMode

修改设备接入实例的计费模式，支持将按需计费模式修改为包年/包月计费模式。
接口约束：当前实例的规格支持包年/包月计费模式时，才可以修改实例的计费模式为包年/包月。支持的实例规格请参见[[产品规格说明](https://support.huaweicloud.com/productdesc-iothub/iot_04_0014.html)](tag:hws)[[产品规格说明](https://support.huaweicloud.com/intl/zh-cn/productdesc-iothub/iot_04_0014.html)](tag:hws_hk)。


- 云服务：IoTDM（IoTDM）
- 接口版本：v5
- 请求方式：`POST /v5/iot/{{project_id}}/iotda-instances/{{instance_id}}/change-charge-mode`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数说明**：实例ID。
    **取值范围**：长度不超过36，由小写字母[a-f]、数字、连接符（-）的组成。
  --period_num
    required    integer    body    **参数说明**：订购设备接入实例的周期数。charge_mode为prePaid时生效，且为必选值。
    **取值范围**：period_type=month（周期类型为月）时，取值为[1，9]；period_type=year（周期类型为年）时，取值为[1，3]"。
  --period_type
    required    string    body    **参数说明**：订购设备接入实例的周期类型（包年、包月等）。charge_mode为prePaid时生效，且为必选值。
    **取值范围**：
    - month：包月
    - year：包年
  --is_auto_pay
    optional    boolean    body    **参数说明**：创建包年/包月实例时可指定，表示是否自动从客户的账户中支付，此字段不影响自动续订的支付方式。
    **取值范围**：true - 自动支付，从账户余额自动扣费; false - 默认值，只提交订单不支付。[需要客户参考["支付包年/包月产品订单"](https://support.huaweicloud.com/api-bpconsole/api_order_00016.html#section0)进行支付，或者在华为云官网页面使用进行支付。](tag:hws)
  --is_auto_renew
    optional    boolean    body    **参数说明**：创建包年/包月实例时可指定，表示是否自动续订，续订的周期和原周期相同，且续订时会自动支付。
    **取值范围**：
    - true：自动续订
    - false：默认值，不自动续订
```

## 请求示例

1. 执行 `hcloud IoTDM ChangeInstanceChargeMode --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDM ChangeInstanceChargeMode --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "is_auto_pay": true,
    "is_auto_renew": true,
    "period_num": 1,
    "period_type": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud IoTDM ChangeInstanceChargeMode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  order_id
    string    **参数说明**：订单号。[查看订单详情请参考[查询订单详情](https://support.huaweicloud.com/api-bpconsole/zh-cn_topic_0075746564.html)。](tag:hws)
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "order_id": "CS22121614500ABCD"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
