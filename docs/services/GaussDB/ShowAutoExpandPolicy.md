# ShowAutoExpandPolicy

查询存储空间自动扩容策略。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/storage/auto-expand-policy`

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
    
    **默认值**：
    
    en-us。
  --instance_id
    required    string    path    **参数解释**：
    
    实例ID，此参数是实例的唯一标识。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in07，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
```

## 请求示例

```bash
hcloud GaussDB ShowAutoExpandPolicy --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  switch_option
    boolean    **参数解释**：
    
    自动扩容策略开关。
  limit_size
    integer    **参数解释**：
    
    存储自动扩容上限，单位GB。
  trigger_available_percent
    integer    **参数解释**：
    
    可用存储空间率。
  step_percent
    integer    **参数解释**：
    
    扩容步长百分比。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "limit_size": 500,
  "step_percent": 20,
  "switch_option": false,
  "trigger_available_percent": 10
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
