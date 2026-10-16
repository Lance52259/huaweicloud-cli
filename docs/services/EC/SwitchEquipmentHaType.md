# SwitchEquipmentHaType

交换双机主备属性

- 云服务：EC（EC）
- 接口版本：v1
- 请求方式：`PUT /v1/{{domain_id}}/enterprise-connect/intelligent-enterprise-gateway/{{ieg_id}}/switch-ha-type`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    租户账号ID
  --ieg_id
    required    string    path    智能企业网关ID
  --active_equipment_id
    required    string    body    主设备ID
  --standby_equipment_id
    required    string    body    备设备ID
```

## 请求示例

1. 执行 `hcloud EC SwitchEquipmentHaType --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EC SwitchEquipmentHaType --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "active_equipment_id": "value",
    "standby_equipment_id": "value"
  },
  "path": {
    "domain_id": "value",
    "ieg_id": "value"
  }
}
```

```bash
hcloud EC SwitchEquipmentHaType --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "active_equipment_id": "3640b547-0164-40ed-9835-5cb194483ac4",
  "standby_equipment_id": "cb4a631d-2e3f-4e33-88f6-ca3fa348c36c"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
