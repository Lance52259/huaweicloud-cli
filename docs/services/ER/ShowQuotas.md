# ShowQuotas

查询租户各类资源的使用情况，如企业路由器的使用量，VPC连接的使用量等。

- 云服务：ER（ER）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/enterprise-router/quotas`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --erId
    optional    array    query    企业路由器ID
  --routeTableId
    optional    array    query    路由表ID
  --type.[N]
    optional    array<string>    query    支持过滤的配额类型：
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

1. 执行 `hcloud ER ShowQuotas --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ER ShowQuotas --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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
    "type.[N]": [
      "value1"
    ],
    "vpcId": [
      "value1"
    ]
  }
}
```

```bash
hcloud ER ShowQuotas --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
