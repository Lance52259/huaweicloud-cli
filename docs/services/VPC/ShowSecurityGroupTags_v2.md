# ShowSecurityGroupTags

查询指定安全组实例的标签信息。

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`GET /v2.0/{{project_id}}/security-groups/{{security_group_id}}/tags`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --security_group_id
    required    string    path    安全组资源ID
```

## 请求示例

```bash
hcloud VPC ShowSecurityGroupTags/v2 --cli-profile=profileName --project_id=value --security_group_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tags.[N].key
    string    功能说明：标签键
    约束：同一资源的key值不能重复。
  tags.[N].value
    string    功能说明：标签值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tags": [
    {
      "key": "key1",
      "value": "value1"
    },
    {
      "key": "key2",
      "value": "value3"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
