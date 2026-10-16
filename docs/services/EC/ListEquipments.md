# ListEquipments

根据智能企业网关ID，查询智能企业网关设备列表

- 云服务：EC（EC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/enterprise-connect/intelligent-enterprise-gateway/{{ieg_id}}/equipment`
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
```

## 请求示例

```bash
hcloud EC ListEquipments --cli-profile=profileName --domain_id=value --ieg_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "equipments": [
    {
      "active_at": "2023-06-15T11:54:09.365Z",
      "cloud_access_status": "NORMAL",
      "esn": "21500104832SN6500002",
      "go_live_at": "2023-07-11T09:22:04.747Z",
      "ha_type": "Active",
      "id": "c56dcc7a-3a15-4fec-9f73-e937036cee1a",
      "ieg_id": "1eaf21ea-0c25-4634-80bc-764a49253dad",
      "name": "ieg-active-e38a",
      "start_up_at": "2023-07-11T09:13:19Z",
      "status": "ONLINE",
      "type": "standard",
      "version": "V300R019C13SPC200"
    }
  ]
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
