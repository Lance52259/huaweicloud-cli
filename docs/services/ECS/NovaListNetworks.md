# NovaListNetworks

查询网络列表。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`GET /v2.1/{{project_id}}/os-networks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --OpenStack-API-Version
    optional    string    header    微版本。
```

## 请求示例

```bash
hcloud ECS NovaListNetworks --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  networks.[N].id
    string    网络的ID
  networks.[N].label
    string    网络的名字
  networks.[N].broadcast
    string    固定为null
  networks.[N].cidr
    string    固定为null
  networks.[N].cidr_v6
    string    固定为null
  networks.[N].dns1
    string    固定为null
  networks.[N].dns2
    string    固定为null
  networks.[N].gateway
    string    固定为null
  networks.[N].gateway_v6
    string    固定为null
  networks.[N].netmask
    string    固定为null
  networks.[N].netmask_v6
    string    固定为null
  networks.[N].bridge
    string    固定为null，UUID格式。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "networks": [
    {
      "broadcast": null,
      "cidr": null,
      "cidr_v6": null,
      "dns1": null,
      "dns2": null,
      "gateway": null,
      "gateway_v6": null,
      "id": "04468f37-500a-4a80-88da-af823e7a1d6c",
      "label": "network_demo1",
      "netmask": null,
      "netmask_v6": null
    },
    {
      "broadcast": null,
      "cidr": null,
      "cidr_v6": null,
      "dns1": null,
      "dns2": null,
      "gateway": null,
      "gateway_v6": null,
      "id": "1fcff959-21d0-4ba8-976a-974cb564c977",
      "label": "network_demo2",
      "netmask": null,
      "netmask_v6": null
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
