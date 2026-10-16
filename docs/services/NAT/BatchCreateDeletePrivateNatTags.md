# BatchCreateDeletePrivateNatTags

- 为指定私网NAT网关实例批量添加或删除标签
- 标签管理服务需要使用该接口批量管理私网NAT网关实例的标签。
- 一个私网NAT网关上最多有10个标签。

- 云服务：NAT（NAT）
- 接口版本：v2
- 请求方式：`POST /v3/{{project_id}}/private-nat-gateways/{{resource_id}}/tags/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_id
    required    string    path    私网NAT网关的ID。
  --action
    required    string    body    功能说明：操作标识。
    取值范围：
    - create：创建
    - delete：删除
  --tags.[N].key
    required    string    body    键。最大长度128个unicode字符。key不能为空。
  --tags.[N].value
    required    string    body    值。每个值最大长度255个unicode字符。
```

## 请求示例

1. 执行 `hcloud NAT BatchCreateDeletePrivateNatTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud NAT BatchCreateDeletePrivateNatTags --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "resource_id": "value"
  }
}
```

```bash
hcloud NAT BatchCreateDeletePrivateNatTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
