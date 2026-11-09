# ChangeVaultChargeMode

修改资源的付费模式，暂时只支持按需资源转包周期资源。
> 该接口目前输入公测阶段，部分region暂时无法使用。

- 云服务：CBR（CBR）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/vaults/change-charge-mode`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --charging_mode
    required    string    body    付费模式，当前仅可选择：pre_paid
  --is_auto_pay
    required    boolean    body    是否自动付费，默认为不自动付费
  --is_auto_renew
    required    boolean    body    到期后是否自动续期，默认不续期
  --period_num
    required    integer    body    创建类型的数量，按年或按月的个数
  --period_type
    required    string    body    创建类型，按年(year)或者按月(month)
  --vault_ids.[N]
    required    array<string>    body    资源列表
  --console_url
    optional    string    body    跳转URL
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CBR ChangeVaultChargeMode --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBR ChangeVaultChargeMode --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "charging_mode": "string",
    "console_url": "string",
    "is_auto_pay": true,
    "is_auto_renew": true,
    "period_num": 0,
    "period_type": "string",
    "vault_ids": [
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
hcloud CBR ChangeVaultChargeMode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  orderId
    string    订单ID
  retCode
    number    变更状态码
  retMsg
    string    变更信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "orderId": "CS2305291628MSG5A",
  "retCode": 0,
  "retMsg": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
