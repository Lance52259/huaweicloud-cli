# ChangeToPeriod

DRS同步和灾备任务按需计费转包周期计费。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/job/{{job_id}}/change-to-period`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --job_id
    required    string    path    转包周期的任务ID。
  --is_auto_pay
    required    boolean    body    是否自动支付
  --is_auto_renew
    required    boolean    body    是否自动续费
  --period_num
    required    integer    body    订单周期数
  --period_type
    required    string    body    订单类型，取值：
    - 2：包月
    - 3：包年
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DRS ChangeToPeriod/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS ChangeToPeriod/v5 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "is_auto_pay": true,
    "is_auto_renew": true,
    "period_num": 1,
    "period_type": "value"
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DRS ChangeToPeriod/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  order_id
    string    订单ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "order_id": "CS2405300934ADBGS"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CMM.1009",
  "error_msg": "Parameter for Provisioning."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
