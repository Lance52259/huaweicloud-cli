# ListEcn

查询租户的企业连接网络列表

- 云服务：EC（EC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/enterprise-connect/enterprise-connect-network`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    租户账号ID
  --enterprise_project_id
    optional    array    query    企业项目id
  --limit
    optional    integer    query    分页查询时每页返回的记录数量
  --marker
    optional    string    query    marker标识，请求此marker之后的数据
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud EC ListEcn --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EC ListEcn --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "enterprise_project_id": [
      "value1"
    ],
    "limit": 1,
    "marker": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud EC ListEcn --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  enterprise_connect_networks.[N].id
    string    企业连接网络ID
  enterprise_connect_networks.[N].project_id
    string    项目ID
  enterprise_connect_networks.[N].domain_id
    string    租户账号ID
  enterprise_connect_networks.[N].name
    string    企业连接网络名字
  enterprise_connect_networks.[N].description
    string    描述信息
  enterprise_connect_networks.[N].bandwidth_size
    integer    带宽
  enterprise_connect_networks.[N].type
    string    企业连接网络类型
  enterprise_connect_networks.[N].area_id
    string    大区ID
  enterprise_connect_networks.[N].region_id
    string    区域ID
  enterprise_connect_networks.[N].ecn_asn
    integer    企业连接网络AS号
  enterprise_connect_networks.[N].ieg_asn
    integer    智能企业网关AS号
  enterprise_connect_networks.[N].vni
    integer    VXLAN网络标识
  enterprise_connect_networks.[N].enterprise_router_ids.[N]
    array<string>    企业路由器ID
  enterprise_connect_networks.[N].vpc_ids.[N]
    array<string>    虚拟私有云ID
  enterprise_connect_networks.[N].bind_ieg_count
    integer    绑定智能企业网关数量
  enterprise_connect_networks.[N].enterprise_project_id
    string    企业项目ID
  enterprise_connect_networks.[N].status
    string    状态
  enterprise_connect_networks.[N].frozen_effect
    integer    冻结效果
  enterprise_connect_networks.[N].hub_enable
    boolean    分支互联开关
  enterprise_connect_networks.[N].created_at
    string    创建时间
  enterprise_connect_networks.[N].updated_at
    string    更新时间
  enterprise_connect_networks.[N].order_id
    string    包周期场景下购买的订单号，按需场景下为空
  enterprise_connect_networks.[N].product_id
    string    包周期场景下购买的订单号，按需场景下为空
  page_info.next_marker
    string    marker标识，请求此marker之后的数据
  page_info.current_count
    integer    当前数量
  total_count
    integer    企业连接网络数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "enterprise_connect_networks": [
    {
      "area_id": "china",
      "bandwidth_size": 10,
      "bind_ieg_count": 0,
      "created_at": "2023-07-11T09:28:08.413Z",
      "description": null,
      "domain_id": "b3c2764feb9645b395cdf899169f86fc",
      "ecn_asn": 65510,
      "enterprise_project_id": "0",
      "enterprise_router_ids": [],
      "frozen_effect": 0,
      "hub_enable": false,
      "id": "6804f4b1-1913-4363-8b77-68c6124879f3",
      "ieg_asn": 65520,
      "name": "ecn-9be2",
      "order_id": "CS2307111727FDL2F",
      "product_id": "OFFI862244144165830656",
      "project_id": "4719047425034edc848b98781092d16c",
      "region_id": null,
      "status": "NORMAL",
      "type": "professional",
      "updated_at": "2023-07-11T09:28:08.413Z",
      "virtual_private_cloud_ids": [],
      "vni": 5037
    }
  ],
  "page_info": {
    "current_count": 10,
    "next_marker": "2023-04-11T02:44:31.856Z"
  },
  "total_count": 10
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
