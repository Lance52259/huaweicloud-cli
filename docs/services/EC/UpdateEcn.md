# UpdateEcn

根据企业连接网络ID，更新企业连接网络

- 云服务：EC（EC）
- 接口版本：v1
- 请求方式：`PUT /v1/{{domain_id}}/enterprise-connect/enterprise-connect-network/{{ecn_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    租户账号ID
  --ecn_id
    required    string    path    企业连接网络ID
  --description
    optional    string    body    描述信息
  --ecn_asn
    optional    integer    body    企业连接网络AS号
  --hub_enable
    optional    boolean    body    分支互联开关
  --ieg_asn
    optional    integer    body    智能企业网关AS号
  --name
    optional    string    body    企业连接网络名字
```

## 请求示例

1. 执行 `hcloud EC UpdateEcn --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EC UpdateEcn --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "ecn_asn": 1,
    "hub_enable": true,
    "ieg_asn": 1,
    "name": "value"
  },
  "path": {
    "domain_id": "value",
    "ecn_id": "value"
  }
}
```

```bash
hcloud EC UpdateEcn --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  area_id
    string    大区ID
  bandwidth_size
    integer    带宽
  bind_ieg_count
    integer    绑定智能企业网关数量
  created_at
    string    创建时间
  description
    string    描述信息
  domain_id
    string    租户账号ID
  ecn_asn
    integer    企业连接网络AS号
  enterprise_project_id
    string    企业项目ID
  enterprise_router_ids
    array    企业路由器列表
  frozen_effect
    integer    冻结效果
  hub_enable
    boolean    分支互联开关
  id
    string    企业连接网络ID
  ieg_asn
    integer    智能企业网关AS号
  name
    string    企业连接网络名字
  order_id
    string    包周期场景下购买的订单号，按需场景下为空
  product_id
    string    包周期场景下购买的订单号，按需场景下为空
  project_id
    string    项目ID
  region_id
    string    区域ID
  status
    string    状态
  type
    string    企业连接网络类型
  updated_at
    string    更新时间
  vni
    integer    VXLAN网络标识
  vpc_ids
    array    虚拟私有云列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "area_id": "string",
  "bandwidth_size": 10,
  "bind_ieg_count": 1,
  "created_at": "2021-12-22T09:12:33.001Z",
  "description": "desc_ecn001",
  "domain_id": "f86340b28ce632fe9a2fw55ff7e1fa4f",
  "ecn_asn": 64512,
  "enterprise_project_id": "0",
  "enterprise_router_ids": [
    "d290f1ee-6c54-4b01-90e6-d701748f0851"
  ],
  "frozen_effect": 0,
  "hub_enable": false,
  "id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
  "ieg_asn": 64513,
  "name": "ecn001",
  "order_id": "CS2307111727FDL2F",
  "product_id": "OFFI862244144165830656",
  "project_id": "0605768a0a80d5762f80c006c7e484aa",
  "region_id": "cn-north-4",
  "status": "NORMAL",
  "type": "standard",
  "updated_at": "2021-12-22T09:12:33.001Z",
  "vni": 5000,
  "vpc_ids": [
    "d290f1ee-6c54-4b01-90e6-d701748f0851"
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
