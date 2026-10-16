# CreateTransitSubnetTag

- 为指定中转子网添加标签
- 一个中转子网上最多有20个标签。
- 此接口为幂等接口：
- 创建时，如果创建的标签已经存在（key相同），则覆盖。

- 云服务：NAT（NAT）
- 接口版本：v2
- 请求方式：`POST /v3/{{project_id}}/transit-subnets/{{resource_id}}/tags`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_id
    required    string    path    中转子网的ID。
  --tag.key
    required    string    body    键。最大长度128个unicode字符。key不能为空。
  --tag.value
    required    string    body    值。每个值最大长度255个unicode字符。
```

## 请求示例

```bash
hcloud NAT CreateTransitSubnetTag --cli-profile=profileName --project_id=value --resource_id=value --tag.key=value --tag.value=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
