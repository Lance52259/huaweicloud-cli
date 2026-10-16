# ShowQuotas

查询单租户在某一项目下DRS服务下的配额信息。

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/quotas`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**：
    
    请求语言类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - en-us：英文
    - zh-cn：中文
    
    **默认取值**：
    
    en-us
```

## 请求示例

```bash
hcloud DRS ShowQuotas/v3 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quotas.resource.type
    string    **参数解释**：
    
    配额类型，用于标识不同维度的资源配额。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - instances：实例的数量配额
    
    **默认取值**：
    
    不涉及
  quotas.resource.min
    integer    **参数解释**：
    
    配额允许的最小值，表示该资源配额的下限。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  quotas.resource.max
    integer    **参数解释**：
    
    配额允许的最大值，表示该资源配额的上限。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  quotas.resource.quota
    integer    **参数解释**：
    
    用户当前配额的实际值，即系统为该用户分配的配额数量。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  quotas.resource.used
    integer    **参数解释**：
    
    用户已使用的配额值，表示当前已占用的资源数量。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": {
    "resource": {
      "max": 9999,
      "min": 0,
      "quota": 9999,
      "type": "instances",
      "used": 41
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
