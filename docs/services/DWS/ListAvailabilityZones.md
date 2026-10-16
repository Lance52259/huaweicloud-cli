# ListAvailabilityZones

在创建实例时，需要配置实例所在的可用区ID，可通过该接口查询可用区的ID。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1.0/{{project_id}}/availability-zones`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud DWS ListAvailabilityZones --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  availability_zones.[N].code
    string    **参数解释**：
    可用区唯一编码。
    **取值范围**：
    不涉及。
  availability_zones.[N].name
    string    **参数解释**：
    可用区名称。
    **取值范围**：
    不涉及。
  availability_zones.[N].status
    string    **参数解释**：
    可用区状态。
    **取值范围**：
    - available：可用。
    - unavailable：不可用。
  availability_zones.[N].public_border_group
    string    **参数解释**：
    可用区组，如：center。
    **取值范围**：
    不涉及。
  count
    integer    **参数解释**：
    可用区数量。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "availability_zones": [
    {
      "code": "az1",
      "name": "AZ1",
      "public_border_group": "center",
      "status": "available"
    }
  ],
  "count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
