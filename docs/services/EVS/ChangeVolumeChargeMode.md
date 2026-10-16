# ChangeVolumeChargeMode

将挂载状态下的云硬盘的计费模式有按需转成包周期，且到期时间和挂载的虚拟机保持一致。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/cloudvolumes/change-charge-mode`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --volume_ids.[N]
    required    array<string>    body    要修改计费模式的云硬盘id列表，可以填写多个
  --bss_param.charging_mode
    optional    string    body    收费模式，只支持预付费。
    - prepaid
  --bss_param.is_auto_pay
    optional    boolean    body    云硬盘的计费模式转成包周期后，是否自动支付
  --bss_param.is_auto_renew
    optional    boolean    body    是否自动续费
  --bss_param.period_num
    optional    integer    body    收费单位对应的数量，1年、1个月
  --bss_param.period_type
    optional    string    body    收费单位，可填年、月
  --bss_param.promoinfo
    optional    string    body    优惠信息，内部参数，console调用时传过来。
  --server_id
    optional    string    body    云硬盘所挂载的虚拟机id, 如果volume_ids中没有多挂载的共享云硬盘，则此参数可无需填写。
```

## 请求示例

1. 执行 `hcloud EVS ChangeVolumeChargeMode --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EVS ChangeVolumeChargeMode --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bss_param": {
      "charging_mode": "value",
      "is_auto_pay": true,
      "is_auto_renew": true,
      "period_num": 1,
      "period_type": "value",
      "promoinfo": "value"
    },
    "server_id": "value",
    "volume_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud EVS ChangeVolumeChargeMode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "order_id": "CS22011914454HQTU"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
