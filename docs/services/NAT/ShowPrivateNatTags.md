# ShowPrivateNatTags

- 查询指定私网NAT网关实例的标签信息。
- 标签管理服务需要使用该接口查询指定私网NAT网关实例的全部标签数据。

- 云服务：NAT（NAT）
- 接口版本：v2
- 请求方式：`GET /v3/{{project_id}}/private-nat-gateways/{{resource_id}}/tags`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_id
    required    string    path    私网NAT网关的ID。
```

## 请求示例

```bash
hcloud NAT ShowPrivateNatTags --cli-profile=profileName --project_id=value --resource_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求id。
  tags.[N].key
    string    键。最大长度128个unicode字符。key不能为空。
  tags.[N].value
    string    值。每个值最大长度255个unicode字符。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "80ef5f21-b81a-4546-b23d-84272507d330",
  "tags": [
    {
      "key": "key1",
      "value": "value1"
    },
    {
      "key": "key2",
      "value": "value2"
    },
    {
      "key": "key3",
      "value": "value3"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
