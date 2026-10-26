# ShowDesktopNetworks

查询桌面vpc、子网、privateIp、EIP、安全组。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/desktops/networks`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --desktop_ids
    optional    array<string>    query    桌面id列表，最小为1，最大为100。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace ShowDesktopNetworks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ShowDesktopNetworks --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace ShowDesktopNetworks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
