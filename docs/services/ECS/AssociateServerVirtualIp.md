# AssociateServerVirtualIp

虚拟IP地址用于为网卡提供第二个IP地址，同时支持与多个弹性云服务器的网卡绑定，从而实现多个弹性云服务器之间的高可用性。

该接口用于给云服务器网卡配置虚拟IP地址：

- 当指定的IP地址是一个不存在的虚拟IP地址时，系统会创建该虚拟IP，并绑定至对应网卡。

- 当指定的IP地址是一个已经创建好的私有IP时，系统会将指定的网卡和虚拟IP绑定。如果该IP的device_owner为空，则仅支持VPC内二三层通信；如果该IP的device_owner为neutron:VIP_PORT，则支持VPC内二三层通信、VPC之间对等连接访问，以及弹性公网IP、VPN、云专线等Internet接入。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`PUT /v1/{{project_id}}/cloudservers/nics/{{nic_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --nic_id
    required    string    path    云服务器网卡ID。
  --nic.ip_address
    required    string    body    网卡即将配置的私有IP的地址。
  --nic.subnet_id
    required    string    body    网卡的子网ID。
  --nic.reverse_binding
    optional    boolean    body    私有IP的allowed_address_pairs属性是否添加网卡的IP/Mac对。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ECS AssociateServerVirtualIp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ECS AssociateServerVirtualIp --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "nic": {
      "ip_address": "192.168.0.7",
      "reverse_binding": true,
      "subnet_id": "d32019d3-bc6e-4319-9c1d-6722fc136a23"
    }
  },
  "path": {
    "nic_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ECS AssociateServerVirtualIp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  port_id
    string    云服务器网卡ID。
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
