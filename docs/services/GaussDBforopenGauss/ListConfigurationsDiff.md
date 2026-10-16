# ListConfigurationsDiff

获取两个参数配置模板的差异列表。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/configurations/comparison`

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
  --source_id
    required    string    body    需要进行比较的参数组模板ID。
  --target_id
    required    string    body    需要进行比较的参数组模板ID，需要与源参数组模板的部署形态相同才可比较。
```

## 请求示例

```bash
hcloud GaussDBforopenGauss ListConfigurationsDiff --cli-profile=profileName --project_id=value --source_id=value --target_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  differences.[N].name
    string    参数名称。
  differences.[N].source_value
    string    比较参数组的参数值。
  differences.[N].target_value
    string    目标参数组的参数值。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "differences": [
    {
      "name": "dn:enable_security_policy",
      "source_value": "on",
      "target_value": "off"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
