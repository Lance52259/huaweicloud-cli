# ShowDesktopNetworks

查询桌面vpc、子网、privateIp、EIP、安全组。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/desktops/networks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --desktop_ids
    optional    array<string>    query    桌面id列表，最小为1，最大为100。
```

## 请求示例

1. 执行 `hcloud Workspace ShowDesktopNetworks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ShowDesktopNetworks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "desktop_ids": [
      "value1"
    ]
  }
}
```

```bash
hcloud Workspace ShowDesktopNetworks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  networks.[N].computer_name
    string    桌面名称。
  networks.[N].computer_id
    string    桌面ID。
  networks.[N].computer_ip
    string    桌面IP。
  networks.[N].network_infos.[N].vpc_info.id
    string    桌面所在vpcId。
  networks.[N].network_infos.[N].vpc_info.name
    string    桌面所在vpc名称。
  networks.[N].network_infos.[N].vpc_info.cidr
    string    桌面所在vpc网段。
  networks.[N].network_infos.[N].subnet_info.id
    string    桌面所在子网Id。
  networks.[N].network_infos.[N].subnet_info.name
    string    桌面所在子网名称。
  networks.[N].network_infos.[N].subnet_info.cidr
    string    桌面所在子网网段。
  networks.[N].network_infos.[N].port_info.id
    string    私有IP唯一标识。
  networks.[N].network_infos.[N].port_info.ip_address
    string    私有IP地址。
  networks.[N].network_infos.[N].public_ip_info.id
    string    弹性IP唯一标识。
  networks.[N].network_infos.[N].public_ip_info.public_ip_address
    string    弹性IP地址。
  networks.[N].network_infos.[N].security_groups.[N].id
    string    安全组ID。
  networks.[N].network_infos.[N].security_groups.[N].name
    string    安全组名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "networks": [
    {
      "computer_id": "string",
      "computer_ip": "string",
      "computer_name": "string",
      "network_infos": [
        {
          "port_info": {
            "id": "string",
            "ip_address": "string"
          },
          "public_ip_info": {
            "id": "string",
            "public_ip_address": "string"
          },
          "security_groups": [
            {
              "id": "string",
              "name": "string"
            }
          ],
          "subnet_info": {
            "cidr": "string",
            "id": "string",
            "name": "string"
          },
          "vpc_info": {
            "cidr": "string",
            "id": "string",
            "name": "string"
          }
        }
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
