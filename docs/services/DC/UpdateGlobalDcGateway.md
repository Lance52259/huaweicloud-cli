# UpdateGlobalDcGateway

更新专线全域接入网关global-dc-gateway的名字，描述等信息

- 云服务：DC（DC）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/dcaas/global-dc-gateways/{{global_dc_gateway_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --global_dc_gateway_id
    required    string    path    全域接入网关ID
  --global_dc_gateway.address_family
    optional    string    body    global-dc-gateway的地址族
  --global_dc_gateway.description
    optional    string    body    描述信息。
  --global_dc_gateway.name
    optional    string    body    global-dc-gateway名字。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DC UpdateGlobalDcGateway --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DC UpdateGlobalDcGateway --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "global_dc_gateway": {
      "address_family": "dual",
      "description": "global-dc-gateway-description",
      "name": "global-dc-gateway-name"
    }
  },
  "path": {
    "global_dc_gateway_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DC UpdateGlobalDcGateway --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  global_dc_gateway.id
    string    专线全域接入网关（global-dc-gateway）ID
  global_dc_gateway.tenant_id
    string    项目ID。
  global_dc_gateway.name
    string    global-dc-gateway名字。
  global_dc_gateway.description
    string    描述信息
  global_dc_gateway.reason
    string    失败原因
  global_dc_gateway.enterprise_project_id
    string    global-dc-gateway所属的企业项目ID。
  global_dc_gateway.global_center_network_id
    string    DGW加载的全球中心网络实例的ID
  global_dc_gateway.bgp_asn
    integer    DGW对应BGP的ASN编号
  global_dc_gateway.region_id
    string    DGW所属Region
  global_dc_gateway.location_name
    string    DGW创建网关设备归属的位置
  global_dc_gateway.locales.en_us
    string    区域英文名称。
  global_dc_gateway.locales.zh_cn
    string    区域中文名称。
  global_dc_gateway.current_peer_link_count
    integer    全域接入网关(GDGW)上关联连接的数量，表示DGW挂载ER的数量
  global_dc_gateway.available_peer_link_count
    integer    该全域接入网关上GDGW允许创建关联连接（PeerLink）的数量
  global_dc_gateway.tags.[N].key
    string    标签键，取值可以包含任意语种字母、数字、空格，以及_.:=+-@特殊字符，但首尾不能含有空格，不能以_sys_开头。
  global_dc_gateway.tags.[N].value
    string    标签值，格式为取值可以包含任意语种字母、数字、空格，以及_.:/=+-@特殊字符。
  global_dc_gateway.admin_state_up
    boolean    该GDGW的管理状态，true为激活状态、false为冻结状态
  global_dc_gateway.status
    string    GDGW资源状态，DOWN (未连接状态), PENDING_UPDATE（连接状态更新中），ACTIVE (已连接状态), ERROR (出错)。
  global_dc_gateway.created_time
    string    创建时间。
  global_dc_gateway.updated_time
    string    更新时间。
  global_dc_gateway.address_family
    string    网关的地址簇，IPv4或者ipv6和IPv4双栈
    - ipv4
    - dual
  request_id
    string    请求ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "global_dc_gateway": "string",
  "request_id": "55ed3599-d48a-4573-b6e7-0af2817dd229"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
