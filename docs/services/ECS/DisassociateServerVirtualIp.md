# DisassociateServerVirtualIp

虚拟IP地址用于为网卡提供第二个IP地址，同时支持与多个弹性云服务器的网卡绑定，从而实现多个弹性云服务器之间的高可用性。

该接口用于解绑定弹性云服务器网卡的虚拟IP地址。解绑后，网卡不会被删除。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`PUT 01 /v1/{{project_id}}/cloudservers/nics/{{nic_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --nic_id
    required    string    path    云服务器网卡ID。
  --nic.ip_address
    required    string    body    网卡即将配置的虚拟IP的地址。
    
    约束：解绑虚拟IP时，ip_address为空字符串
  --nic.subnet_id
    required    string    body    云服务器添加网卡的信息。
    
    约束：解绑虚拟IP时，subnet_id为空字符串
  --nic.reverse_binding
    optional    boolean    body    虚拟IP的allowed_address_pairs属性是否添加网卡的IP/Mac对。
```

## 请求示例

1. 执行 `hcloud ECS DisassociateServerVirtualIp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ECS DisassociateServerVirtualIp --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "nic": {
      "ip_address": "value",
      "reverse_binding": true,
      "subnet_id": "value"
    }
  },
  "path": {
    "nic_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ECS DisassociateServerVirtualIp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  port_id
    string    云服务器网卡ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "port_id": "d32019d3-bc6e-4319-9c1d-6722fc136a23"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
