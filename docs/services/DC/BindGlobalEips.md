# BindGlobalEips

绑定GEIP操作

- 云服务：DC（DC）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/dcaas/connect-gateways/{{connect_gateway_id}}/binding-global-eips`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connect_gateway_id
    required    string    path    互联网关ID
  --gcb_id
    optional    string    body    带宽包id
  --global_eips.[N].global_eip_id
    optional    string    body    全局弹性公网IP的ID
  --global_eips.[N].type
    optional    string    body    geip子网类型
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DC BindGlobalEips --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DC BindGlobalEips --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "gcb_id": "2646b256-3cfe-421b-ae8b-9fd7c4114284",
    "global_eips": [
      {
        "global_eip_id": "2646b256-3cfe-421b-ae8b-9fd7c4114284",
        "type": "IP_ADDRESS"
      }
    ]
  },
  "path": {
    "connect_gateway_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DC BindGlobalEips --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  request_id
    string    请求ID
  global_eips.global_eip_id
    string    geip的id
  global_eips.global_eip_segment_id
    string    网段geip的id
  global_eips.status
    string    geip的绑定状态
  global_eips.type
    string    geip类型：IP_ADDRESS/IP_SEGMENT
  global_eips.error_message
    string    geip绑定失败的原因
  global_eips.cidr
    string    geip的地址ip/mask
  global_eips.address_family
    string    geip的地址簇
  global_eips.ie_vtep_ip
    string    CloudPond的集群vtepIp
  global_eips.created_time
    string    geip绑定时间
  global_eips.gcb_id
    string    带宽包的id
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "global_eips": {
    "address_family": "string",
    "cidr": "string",
    "created_time": "string",
    "error_message": "string",
    "gcb_id": "string",
    "global_eip_id": "string",
    "global_eip_segment_id": "string",
    "ie_vtep_ip": "string",
    "status": "ACTIVE",
    "type": "IP_ADDRESS"
  },
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
