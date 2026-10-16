# ShowNetworkAvailableIp

查询网络可用的IP接口用于查找指定网络中未被占用的IP地址。该接口适用于以下场景：在网络规划、资源分配或故障排查时，用户需要快速获取可用的IP地址信息。使用该接口的前提条件是用户具有访问目标网络的权限，并且需要提供有效的网络范围（如子网掩码或IP段）。查询完成后，接口将返回指定网络中未被占用的IP地址列表，用户可以根据结果进行IP地址的分配或进一步操作。若网络不可达、权限不足或网络范围有误，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/networks/{{network_name}}/network-ip-availabilities`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --network_name
    required    string    path    **参数解释**：网络ID。取值自网络详情的metadata.name字段。
    **约束限制**：1 - 64字符，字母、数字和中划线。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --network_id
    required    string    query    **参数解释**：子网ID。取值自网络详情status.subnets字段中的networkId字段。
    **约束限制**：1 - 64字符，字母、数字和中划线。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud ModelArts ShowNetworkAvailableIp --cli-profile=profileName --project_id=value --network_name=value --network_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    **参数解释**：子网的名称。
    **取值范围**：不涉及。
  networkId
    string    **参数解释**：子网的ID。
    **取值范围**：不涉及。
  subnetIpAvailability.[N].cidr
    string    **参数解释**：子网的cidr。
    **取值范围**：不涉及。
  subnetIpAvailability.[N].ipVersion
    integer    **参数解释**：网络版本。
    **取值范围**：可选值如下：
    - 4：代表ipV4
  subnetIpAvailability.[N].usedIps
    integer    **参数解释**：已使用的IP数量。
    **取值范围**：不涉及。
  subnetIpAvailability.[N].totalIps
    integer    **参数解释**：子网中总的IP数量。
    **取值范围**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "name": "default-subnet",
  "networkId": "2526defb-8b30-4fa9-82ab-e7dde66ef16a",
  "subnetIpAvailability": [
    {
      "cidr": "172.18.0.0/16",
      "ipVersion": 4,
      "totalIps": 65531,
      "usedIps": 13
    }
  ]
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "ModelArts.50025001",
  "error_msg": "Network not exist."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
