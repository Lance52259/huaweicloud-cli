# ChangeServerNetworkInterface

更新云服务器指定网卡属性，当前仅支持更新网卡IP。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/cloudservers/{{server_id}}/os-interface/{{port_id}}/change-network-interface`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --port_id
    required    string    path    网卡port id
  --server_id
    required    string    path    云服务器ID。
  --ip_address
    optional    string    body    IPv4地址，为空字符串时表示随机更新网卡IPv4地址。
    
    约束：
    - 该参数和ipv6_address必须指定一个。
    - 该参数和ipv6_address不能同时指定。
  --ipv6_address
    optional    string    body    IPv6地址，为空字符串时表示随机更新网卡IPv6地址。
    
    约束：
    - 该参数和ip_address必须指定一个。
    - 该参数和ip_address不能同时指定。
  --subnet_id
    optional    string    body    子网ID ，UUID格式。更新IP地址时，必须指定该参数；更新IPv6地址时，该参数可以不填。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ECS ChangeServerNetworkInterface --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ECS ChangeServerNetworkInterface --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "ip_address": "192.168.1.159",
    "ipv6_address": "2001:db8:a583:578:192:168:1:159",
    "subnet_id": "7bf939cc-167f-49d5-a933-9cca504210ab"
  },
  "path": {
    "port_id": "value",
    "project_id": "value",
    "server_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ECS ChangeServerNetworkInterface --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    网卡ID。
  subnet_id
    string    子网ID。
  ip_address
    string    网卡IPv4地址。
  ipv6_address
    string    网卡IPv6地址，未开通IPv6协议的网卡不返回该字段。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "6bcb3ac6-c5f7-45a8-b6df-aadc6839c2d9",
  "ip_address": "192.168.1.159",
  "ipv6_address": "2001:db8:a583:578:192:168:1:159",
  "subnet_id": "7bf939cc-167f-49d5-a933-9cca504210ab"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
