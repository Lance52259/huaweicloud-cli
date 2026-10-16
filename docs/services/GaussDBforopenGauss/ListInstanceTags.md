# ListInstanceTags

查询指定实例的用户标签信息。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/tags`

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
  --instance_id
    required    string    path    **参数解释**:
    实例ID，此参数是用户创建实例的唯一标识。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
```

## 请求示例

```bash
hcloud GaussDBforopenGauss ListInstanceTags --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tags.[N].key
    string    标签键。最大长度36个unicode字符，key不能为空。
    字符集：0-9，A-Z，a-z，“_”，“-”，中文。
  tags.[N].value.[N]
    array<string>    标签值。最大长度43个unicode字符，可以为空字符串。
    字符集：0-9，A-Z，a-z，“_”，“.”，“-”，中文。
  total_count
    integer    总记录数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tags": [
    {
      "key": "key1",
      "value": [
        "value1",
        "value2"
      ]
    },
    {
      "key": "key2",
      "value": [
        "value2",
        "value3"
      ]
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
