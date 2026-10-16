# ShowServerlessComputeAbilityPolicy

查询Serverless算力策略。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/serverless/policy`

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
hcloud GaussDB ShowServerlessComputeAbilityPolicy --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  current_vcpus
    string    **参数描述**：
    
    当前算力。
    
    **取值范围**：
    
    介于最大算力和最小算力之间。
  min_vcpus
    string    **参数解释**：
    
    最小算力。
    
    **取值范围**：
    
    ≥0.5。
  max_vcpus
    string    **参数解释**：
    
    最大算力。
    
    **取值范围**：
    
    ≥4。
  scale_out_switch
    boolean    **参数解释**:
    
    增删只读节点开关。
    
    **取值范围**：
    - true: 开启增删只读节点。
    - false: 关闭增删只读节点。
  max_readonly_node_count
    integer    **参数解释**：
    
    最大只读节点个数。
    
    **取值范围**：
    
    ≥2。
  min_readonly_node_count
    integer    **参数解释**：
    
    最小只读节点个数。
    
    **取值范围**：
    
    ≥1。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "current_vcpus": 2,
  "max_readonly_node_count": null,
  "max_vcpus": 6,
  "min_readonly_node_count": null,
  "min_vcpus": 2,
  "scale_out_switch": false
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
