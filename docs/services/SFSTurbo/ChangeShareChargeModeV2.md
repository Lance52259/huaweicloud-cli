# ChangeShareChargeModeV2

修改文件系统计费模式由按需转为包周期。

- 云服务：SFSTurbo（SFSTurbo）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/sfs-turbo/shares/{{share_id}}/change-charge-mode`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --share_id
    required    string    path    文件系统ID
  --bss_param.period_num
    required    integer    body    包周期订购的周期数
  --bss_param.period_type
    required    integer    body    包周期的类型，可选包年或包月，2 表示包月，3 表示包年
  --bss_param.is_auto_pay
    optional    integer    body    是否生成订单后自动扣款。0表示不自动续费，1表示自动续费。
  --bss_param.is_auto_renew
    optional    integer    body    是否自动续费。0表示不自动续费，1表示自动续费。
```

## 请求示例

1. 执行 `hcloud SFSTurbo ChangeShareChargeModeV2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SFSTurbo ChangeShareChargeModeV2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bss_param": {
      "is_auto_pay": 1,
      "is_auto_renew": 1,
      "period_num": 1,
      "period_type": 1
    }
  },
  "path": {
    "project_id": "value",
    "share_id": "value"
  }
}
```

```bash
hcloud SFSTurbo ChangeShareChargeModeV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  order_ids.[N]
    array<string>    转包周期生成的订单数组
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "order_ids": [
    "CS2501082xxxxxxxx",
    "CS2501082xxxxxxxx"
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "errCode": "SFS.TURBO.0001",
  "errMsg": "parameter error"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "errCode": "SFS.TURBO.0005",
  "errMsg": "Internal server error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
