# ListResourceInstanceTag

查询单个资源的资源标签。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/{{resource_type}}/{{resource_id}}/tags`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_id
    required    string    path    **参数解释**:
    资源ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --resource_type
    required    string    path    **参数解释**:
    由标签管理服务定义的资源类别，企业主机安全服务调用此接口时资源类别为hss
    **约束限制**:
    不涉及
    **取值范围**:
    - hss：hss
    **默认取值**:
    不涉及
```

## 请求示例

```bash
hcloud HSS ListResourceInstanceTag --cli-profile=profileName --project_id=value --resource_id=value --resource_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tags.[N].key
    string    **参数解释**:
    键。
    **约束限制**:
    key不能为空。
    **取值范围**:
    字符长度1-128位。
    **默认取值**:
    不涉及
  tags.[N].value
    string    **参数解释**:
    值。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位。
    **默认取值**:
    不涉及
  sys_tags.[N].key
    string    **参数解释**:
    键。
    **约束限制**:
    key不能为空。
    **取值范围**:
    字符长度1-128位。
    **默认取值**:
    不涉及
  sys_tags.[N].value
    string    **参数解释**:
    值。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位。
    **默认取值**:
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "sys_tags": [
    {
      "key": "_sys_enterprise_project_id",
      "value": "0"
    }
  ],
  "tags": [
    {
      "key": "2d0fe7824005bf001220ad9d892e86f8af44XXXXXXXXXXX",
      "value": "HSSTestValue1"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
