# ListAiPolicyDetail

查询策略详情。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/ai/policy/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --policy_id
    required    string    query    **参数解释**：
    策略组ID
    **约束限制**：
    必填
    **取值范围**：
    最小值0，最大值9223372036854775807
    **默认取值**：
    不涉及
  --policy_name
    required    string    query    **参数解释**：
    策略名称
    **约束限制**：
    必填
    **取值范围**：
    - 0: 意图行为一致性检测
    - 1: 命令执行控制
    - 2: 文件访问控制
    - 3: 敏感信息检测
    - 4: 角色限定
    
    **默认取值**：
    不涉及
```

## 请求示例

```bash
hcloud HSS ListAiPolicyDetail --cli-profile=profileName --project_id=value --policy_id=value --policy_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  content
    string    **参数解释**:
    策略详情
    **取值范围**:
    字符长度0-65535位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "content": "[{\"action\":1,\"description\":\"1\",\"enabled\":false,\"example\":\"1\",\"id\":3,\"isDefault\":true,\"updateTime\":1779591474218,\"value\":\"command_3\"}]"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
