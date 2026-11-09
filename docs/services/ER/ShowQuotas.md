# ShowQuotas

查询租户各类资源的使用情况，如企业路由器的使用量，VPC连接的使用量等。

- 云服务：ER（ER）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/enterprise-router/quotas`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --erId
    optional    array    query    企业路由器ID
  --routeTableId
    optional    array    query    路由表ID
  --type
    optional    array    query    支持过滤的配额类型：
    - er_instance: 企业路由器实例的配额和使用量
    - dc_attachment: 云专线网关连接的配额和使用量
    - vpc_attachment: VPC连接的配额和使用量
    - vpn_attachment: VPN网关连接的配额和使用量
    - peering_attachment：云连接实例连接的配额和使用量
    - can_attachment: 智能接入网关连接的配额和使用量
    - route_table: 路由表的配额和使用量
    - static_route: 静态路由的配额和使用量
    - vpc_er: 每个vpc可以接入的企业路由器数量和当前使用量
    - flow_log: 每个连接可以创建的流日志数量
  --vpcId
    optional    array    query    VPC ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ER ShowQuotas --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ER ShowQuotas --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "erId": [
      "value1"
    ],
    "routeTableId": [
      "value1"
    ],
    "type": [
      "value1"
    ],
    "vpcId": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ER ShowQuotas --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quotas.[N].quota_key
    string    配额类型
  quotas.[N].quota_limit
    integer    可用的配额数，-1 代表不受限制
  quotas.[N].used
    integer    已使用的配额数量
  quotas.[N].unit
    string    用量单位
  page_info.next_marker
    string    下一页的marker，为空时表示最后一页
  page_info.current_count
    integer    当前列表中资源数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": [
    {
      "quota_key": "er_instance",
      "quota_limit": 1,
      "unit": "count",
      "used": 0
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
