# ChangePaymentModeNew

设置实例付费/免费模式

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/clouddba/change-payment-mode`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id_list.[N]
    required    array<string>    body    实例ID列表
  --engine_type
    optional    string    body    引擎类型
  --open_dead_lock
    optional    boolean    body    是否打开死锁分析
  --open_full_sql
    optional    boolean    body    是否打开全量SQL
  --open_lock_blocking
    optional    boolean    body    是否打开锁阻塞
  --open_slow_sql
    optional    boolean    body    是否打开慢SQL
  --open_transaction
    optional    boolean    body    是否打开历史事务
  --payment_mode
    optional    boolean    body    true: 设置为付费, false: 设置为免费
  --resource_type
    optional    string    body    资源类型
```

## 请求示例

1. 执行 `hcloud DAS ChangePaymentModeNew --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ChangePaymentModeNew --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "engine_type": "value",
    "instance_id_list": [
      {}
    ],
    "open_dead_lock": true,
    "open_full_sql": true,
    "open_lock_blocking": true,
    "open_slow_sql": true,
    "open_transaction": true,
    "payment_mode": true,
    "resource_type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DAS ChangePaymentModeNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  success
    boolean    是否成功
  can_set_free_time
    number    可恢复为免费实例的时间
  error_msg
    string    错误信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "success": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
