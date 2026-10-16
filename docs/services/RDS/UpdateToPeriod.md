# UpdateToPeriod

RDS实例按需转包周期

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/to-period`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    required    string    header    语言
  --instance_id
    required    string    path    操作的实例ID
  --period_num
    required    integer    body    周期数。
  --period_type
    required    string    body    周期类型。MONTH：月；YEAR：年
  --auto_pay_policy
    optional    string    body    是否自动支付。YES：自动扣费；NO：手动支付（默认）
  --auto_renew_policy
    optional    string    body    是否到期自动续期。YES：自动续费；NO：不自动续费（默认）
```

## 请求示例

1. 执行 `hcloud RDS UpdateToPeriod --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS UpdateToPeriod --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "auto_pay_policy": "value",
    "auto_renew_policy": "value",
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
hcloud RDS UpdateToPeriod --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "order_id": "CS2408170728W40QZ"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200005",
  "error_msg": "Parameter error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
