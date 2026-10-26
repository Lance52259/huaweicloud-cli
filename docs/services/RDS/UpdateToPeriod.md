# UpdateToPeriod

RDS实例按需转包周期

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/to-period`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud RDS UpdateToPeriod --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS UpdateToPeriod --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RDS UpdateToPeriod --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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
