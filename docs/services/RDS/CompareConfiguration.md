# CompareConfiguration

比较参数模板

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/configurations/difference`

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
    
    - en-us
    - zh-cn
    **默认取值**：
    
    en-us。
  --source_id
    required    string    body    **参数解释**：
    
    源参数模板id。
    
    **约束限制**：
    
    不涉及。
  --target_id
    required    string    body    **参数解释**：
    
    目标参数模板id。
    
    **约束限制**：
    
    不涉及。
```

## 请求示例

```bash
hcloud RDS CompareConfiguration --cli-profile=profileName --project_id=value --source_id=value --target_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "parameters": [
    {
      "name": "parameter1",
      "source_value": "OFF",
      "target_value": "ON"
    },
    {
      "name": "parameter2",
      "source_value": "300",
      "target_value": "127"
    }
  ],
  "source_id": "3bc1e9cc0d34404b9225ed7a58fb284epr01",
  "source_name": "parameter-group-1",
  "target_id": "6f906cd03be84aff81cd41c4c61434e0pr01",
  "target_name": "parameter-group-2"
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
