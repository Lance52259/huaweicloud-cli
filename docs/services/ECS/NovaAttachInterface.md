# NovaAttachInterface

给云服务器添加一张网卡。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`POST /v2.1/{{project_id}}/servers/{{server_id}}/os-interface`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_id
    required    string    path    云服务器ID。
  --interfaceAttachment.fixed_ips.[N].ip_address
    optional    string    body    IP地址。
  --interfaceAttachment.net_id
    optional    string    body    Network ID。
    
    有port_id时，该参数不起作用。
  --interfaceAttachment.port_id
    optional    string    body    Port ID。
    
    port_id和net_id不能同时传入。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ECS NovaAttachInterface --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ECS NovaAttachInterface --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "interfaceAttachment": {
      "fixed_ips": [
        {
          "ip_address": "192.168.1.3"
        }
      ],
      "net_id": "3cb9bc59-5699-4588-a4b1-b87f96708bc6",
      "port_id": "ce531f90-199f-48c0-816c-13e38010b442"
    }
  },
  "path": {
    "project_id": "value",
    "server_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ECS NovaAttachInterface --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  interfaceAttachment.fixed_ips.[N].ip_address
    string    网卡私网IP信息。
  interfaceAttachment.fixed_ips.[N].subnet_id
    string    网卡私网IP对应子网信息。
  interfaceAttachment.mac_addr
    string    网卡Mac地址信息。
  interfaceAttachment.net_id
    string    网卡端口所属网络ID。
  interfaceAttachment.port_id
    string    网卡端口ID。
  interfaceAttachment.port_state
    string    网卡端口状态。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "interfaceAttachment": {
    "fixed_ips": [
      {
        "ip_address": "10.0.1.11",
        "subnet_id": "d9cfef77-0151-4c2a-9ed5-d951ada8adf3"
      }
    ],
    "mac_addr": "fa:16:3e:63:75:b2",
    "net_id": "0dc714fa-9022-4a03-bb22-9821a396bb9d",
    "port_id": " ce531f90-199f-48c0-816c-13e38010b442",
    "port_state": "DOWN"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
