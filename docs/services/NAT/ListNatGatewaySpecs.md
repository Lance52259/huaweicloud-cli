# ListNatGatewaySpecs

支持创建的NAT网关规格列表。

- 云服务：NAT（NAT）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/nat_gateway_specs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud NAT ListNatGatewaySpecs --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  specs.[N]
    array<string>    可创建的NAT网关实例列表
    取值范围：
    - 1：小型，SNAT最大连接数10000
    - 2：中型，SNAT最大连接数50000
    - 3：大型，SNAT最大连接数200000
    - 4：超大型，SNAT最大连接数1000000
    - 5：企业型，SNAT最大连接数10000000
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  "1",
  "2",
  "3",
  "4"
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
