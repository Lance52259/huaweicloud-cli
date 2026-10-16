# DeleteNatGatewayTag

- 删除指定公网NAT网关资源实例的标签信息。

- 云服务：NAT（NAT）
- 接口版本：v2
- 请求方式：`DELETE /v3/{{project_id}}/nat_gateways/{{nat_gateway_id}}/tags/{{key}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --key
    required    string    path    标签key。
  --nat_gateway_id
    required    string    path    公网NAT网关id。
```

## 请求示例

```bash
hcloud NAT DeleteNatGatewayTag --cli-profile=profileName --project_id=value --key=value --nat_gateway_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 204）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 204）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
