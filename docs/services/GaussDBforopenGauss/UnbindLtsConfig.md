# UnbindLtsConfig

解除关联LTS日志流。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`DELETE /v3/{{project_id}}/instances/logs/lts-config`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
      - zh-cn
      - en-us
    
    **默认取值**:
    en-us
  --list.[N].instance_id
    required    string    body    **参数解释**:
    实例ID。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
  --list.[N].log_type
    required    string    body    **参数解释**:
    日志类型。
    **约束限制**:
    不涉及。
    **取值范围**:
    - audit_log：审计日志。
    
    **默认取值**:
    不涉及。
```

## 请求示例

```bash
hcloud GaussDBforopenGauss UnbindLtsConfig --cli-profile=profileName --project_id=value --list.[N].instance_id=value --list.[N].log_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    **参数解释**:
    解除LTS日志流任务ID。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "5cbb8a90-2253-4cff-8a13-49aa8f31dfb5"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
