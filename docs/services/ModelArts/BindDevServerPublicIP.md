# BindDevServerPublicIP

Lite Server服务器绑定的EIP接口用于将弹性公网IP（EIP）绑定到Lite Server服务器上。该接口适用于以下场景：当用户需要为Lite Server服务器分配一个固定的公网IP地址，以便从外部网络访问服务器时，可以通过此接口将指定的EIP绑定到服务器上。使用该接口的前提条件是Lite Server服务器已创建且处于运行状态，用户具有绑定EIP的权限，且指定的EIP已存在且未被其他资源使用。绑定操作完成后，EIP将成功绑定到Lite Server服务器上，服务器可以通过该EIP从外部网络访问。若Lite Server服务器不存在、已处于停止状态、指定的EIP不存在或已被使用，或用户无权限操作，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/dev-servers/{{id}}/publicips`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    **参数解释**：Lite Server ID。
    **约束限制**：必填。
    **取值范围**：1 - 64字符。
    **默认取值**：不涉及。
  --public_ip_id
    optional    string    body    **参数解释**：EIP的ID。
    **约束限制**：必填。
    **取值范围**：1 - 64字符。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud ModelArts BindDevServerPublicIP --cli-profile=profileName --project_id=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  public_ips.[N].id
    string    **参数解释**：EIP的ID。
    **约束限制**：必填。
    **取值范围**：1 - 64字符。
    **默认取值**：不涉及。
  public_ips.[N].address
    string    **参数解释**：EIP的IP地址。
    **约束限制**：必填。
    **取值范围**：1 - 64字符，标准IPv4地址。
    **默认取值**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "public_ips": [
    {
      "address": "127.0.0.1",
      "id": "5341c073-5e19-4bcc-97c4-0c6d4cc78cca"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
