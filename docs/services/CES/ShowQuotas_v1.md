# ShowQuotas

查询用户可以创建的资源配额总数及当前使用量，当前仅有告警规则一种资源类型。

- 云服务：CES（CES）
- 接口版本：v1
- 请求方式：`GET /V1.0/{{project_id}}/quotas`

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
hcloud CES ShowQuotas/v1 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quotas.resources.[N].type
    string    **参数解释**：
    配额类型。
    **取值范围**：
    枚举值说明：  
    - alarm：告警规则
  quotas.resources.[N].used
    integer    **参数解释**：
    已使用配额数。
    **取值范围**：
    不涉及。
  quotas.resources.[N].unit
    string    **参数解释**：
    单位。
    **取值范围**：
    长度为[0,32]个字符。
  quotas.resources.[N].quota
    integer    **参数解释**：
    配额总数。
    **取值范围**：
    不涉及。
  quotas.resources.[N].min
    integer    **参数解释**：
    最小值。
    **取值范围**：
    不涉及。
  quotas.resources.[N].max
    integer    **参数解释**：
    最大值。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": {
    "resources": [
      {
        "quota": 1000,
        "type": "alarm",
        "unit": "",
        "used": 10
      }
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
