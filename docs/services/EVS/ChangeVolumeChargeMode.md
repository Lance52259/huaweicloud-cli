# ChangeVolumeChargeMode

将挂载状态下的云硬盘的计费模式有按需转成包周期，且到期时间和挂载的虚拟机保持一致。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/cloudvolumes/change-charge-mode`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud EVS ChangeVolumeChargeMode --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EVS ChangeVolumeChargeMode --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "bss_param": {
      "charging_mode": "prepaid",
      "is_auto_pay": false,
      "is_auto_renew": false,
      "period_num": 1,
      "period_type": "month",
      "promoinfo": "string"
    },
    "server_id": "string",
    "volume_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud EVS ChangeVolumeChargeMode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
