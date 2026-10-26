# ShowV2Compute

查看指定计算资源的详细信息。此接口为同步接口。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/workspaces/{{workspace_id}}/computes/{{compute_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --compute_id
    required    string    path    **参数解释**：计算资源ID。可通过[查询计算资源列表]获取计算资源ID(ListV2Computes.xml)。
    **约束限制**：不涉及。
    **取值范围**：长度为1-36个英文字母、数字和中划线的组合。
    **默认取值**：不涉及。
  --workspace_id
    required    string    path    **参数解释**：**参数解释**：工作空间ID，可通过[获取工作空间ID](aidatalake_02_0044.xml)获取。
    **约束限制**：不涉及。 
    **取值范围**：长度为32-36个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud AIDataLake ShowV2Compute --cli-profile=profileName --compute_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "capacity": [
    {
      "capacity": 1000,
      "resource_id": "cpu.03141229-84cd-4b1b-9733-dd124320c125",
      "spec_code": "aidatalake.cpu.x86.general.1c4g",
      "type": "CPU"
    }
  ],
  "charge_mode": "postPaid",
  "create_time": "2025-01-10T03:37:12.000+00:00",
  "creator": {
    "domain_id": "domain_id",
    "domain_name": "domain_name",
    "user_id": "user_id",
    "user_name": "user_name"
  },
  "description": "description",
  "error": {},
  "id": "03141229-84cd-4b1b-9733-dd124320c125",
  "name": "compute-01",
  "prometheus_config": {
    "aom_prometheus_id": "prometheus-001",
    "enable": true
  },
  "status": "RUNNING",
  "tags": [
    {
      "key": "test",
      "value": "ai"
    }
  ],
  "update_time": "2025-01-10T03:37:12.000+00:00"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
