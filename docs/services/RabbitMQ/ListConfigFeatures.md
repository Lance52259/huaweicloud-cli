# ListConfigFeatures

查询特性开关列表。

- 云服务：RabbitMQ（RabbitMQ）
- 接口版本：v2
- 请求方式：`GET /v2/config/features`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud RabbitMQ ListConfigFeatures --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  features.[N].featureId
    string    **参数解释**：
    特性ID。    
    **取值范围**：
    不涉及。
  features.[N].status
    integer    **参数解释**：
    状态。 
    **取值范围**：
    - 1：特性开启。
    - 0：特性关闭。
  features.[N].description
    string    **参数解释**：
    特性描述。 
    **取值范围**：
    不涉及。
  totalRecord
    integer    **参数解释**：
    总特性数量。 
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "features": [
    {
      "description": "run log task feature switch",
      "featureId": "rabbitmq_run_log_enable",
      "status": 0
    },
    {
      "description": "pdp5 check permission enable",
      "featureId": "pdp5_auth_enable",
      "status": 1
    }
  ],
  "totalRecord": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
