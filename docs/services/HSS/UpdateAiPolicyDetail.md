# UpdateAiPolicyDetail

修改策略详情，该接口非常复杂，不建议通过API调用，推荐使用华为云console页面修改。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`PUT /v5/{{project_id}}/ai/policy/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --content
    required    string    body    **参数解释**：
    策略详情
    **约束限制**：
    必填
    **取值范围**：
    字符长度1-65535位
    **默认取值**：
    不涉及
  --policy_id
    required    string    body    **参数解释**:
    策略ID
    **约束限制**:
    必填
    **取值范围**:
    字符长度1-20位
    **默认取值**:
    不涉及
  --policy_name
    required    string    body    **参数解释**：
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
hcloud HSS UpdateAiPolicyDetail --cli-profile=profileName --project_id=value --content=value --policy_id=value --policy_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
