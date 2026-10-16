# ChangeChargeMode

设置实例付费/免费模式

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/cloud-dba/change-payment-mode`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --datastore_type
    required    string    body    引擎类型
  --instance_id_list.[N]
    required    array<string>    body    实例ID列表
  --payment_mode
    optional    boolean    body    true: 设置为付费, false: 设置为免费
```

## 请求示例

1. 执行 `hcloud DAS ChangeChargeMode --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ChangeChargeMode --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "datastore_type": "value",
    "instance_id_list": [
      {}
    ],
    "payment_mode": true
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DAS ChangeChargeMode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  success
    boolean    是否成功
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
