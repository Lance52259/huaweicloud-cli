# UpdatePublicipPool

更新公网IP池详情。

- 云服务：EIP（EIP）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/eip/publicip-pools/{{publicip_pool_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --publicip_pool_id
    required    string    path    公网ip池唯一标识。
  --publicip_pool.allow_share_bandwidth_types.[N]
    optional    array<string>    body    - 功能说明：表示此publicip可以加入的共享带宽类型列表，如果为空列表，则表示该publicip不能加入任何共享带宽
    - 约束与限制：publicip只能加入到有该带宽类型的共享带宽中
  --publicip_pool.billing_info.order_id
    optional    string    body    订单信息
  --publicip_pool.billing_info.product_id
    optional    string    body    产品id
  --publicip_pool.created_at
    optional    string    body    - 功能说明：公网IP池创建时间
  --publicip_pool.description
    optional    string    body    - 功能说明：描述
  --publicip_pool.enterprise_project_id
    optional    string    body    - 功能说明：企业项目ID。最大长度36字节,带“-”连字符的UUID格式，或者是字符串“0”。创建弹性公网IP时，给弹性公网IP绑定企业项目ID。
  --publicip_pool.id
    optional    string    body    - 功能说明：公网IP池id
  --publicip_pool.name
    optional    string    body    - 功能说明：公网IP池名字
  --publicip_pool.per_bandwidth_type
    optional    string    body    - 功能说明：通过弹性公网IP池购买EIP时带着独享带宽的询价
  --publicip_pool.project_id
    optional    string    body    [项目ID](tag:srg)
    [项目ID，获取项目ID请参见[获取项目ID](https://support.huaweicloud.com/api-vpc/vpc_api_0011.html)](tag:hws)
    [项目ID，获取项目ID请参见[获取项目ID](https://support.huaweicloud.com/intl/zh-cn/api-vpc/vpc_api_0011.html)](tag:hws_hk)
  --publicip_pool.public_border_group
    optional    string    body    - 功能说明：中心还是边缘。公网IP池取值为center
  --publicip_pool.shared
    optional    boolean    body    - 功能说明：是否共享
  --publicip_pool.size
    optional    integer    body    - 功能说明：池子大小
  --publicip_pool.status
    optional    string    body    - 功能说明：状态
  --publicip_pool.tags.[N].key
    optional    string    body    功能说明：键。同一资源的key值不能重复。
  --publicip_pool.tags.[N].value
    optional    string    body    功能说明：值列表。
  --publicip_pool.type
    optional    string    body    - 功能说明：类型
    - 取值范围：
      - spec_bgp：专属离散动态
      - spec_sbgp：专属离散静态
  --publicip_pool.updated_at
    optional    string    body    - 功能说明：公网IP池更新时间
  --publicip_pool.used
    optional    integer    body    - 功能说明：已经使用的ip数量
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud EIP UpdatePublicipPool/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EIP UpdatePublicipPool/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "publicip_pool": {
      "allow_share_bandwidth_types": [
        {}
      ],
      "billing_info": {
        "order_id": "string",
        "product_id": "string"
      },
      "created_at": "string",
      "description": "string",
      "enterprise_project_id": "string",
      "id": "string",
      "name": "string",
      "per_bandwidth_type": "string",
      "project_id": "string",
      "public_border_group": "string",
      "shared": true,
      "size": 0,
      "status": "string",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "type": "spec_bgp",
      "updated_at": "string",
      "used": 0
    }
  },
  "path": {
    "project_id": "value",
    "publicip_pool_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud EIP UpdatePublicipPool/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  publicip_pool.id
    string    公网IP池id
  publicip_pool.name
    string    公网IP池名字
  publicip_pool.status
    string    状态
  publicip_pool.type
    string    取值, spec_bgp(专属离散动态), spec_sbgp(专属离散静态)
  publicip_pool.description
    string    描述
  publicip_pool.project_id
    string    租户id
  publicip_pool.size
    integer    池子大小
  publicip_pool.used
    integer    已经使用的ip数量
  publicip_pool.created_at
    string    公网IP池创建时间
  publicip_pool.updated_at
    string    公网IP池更新时间
  publicip_pool.billing_info.order_id
    string    订单信息
  publicip_pool.billing_info.product_id
    string    产品id
  publicip_pool.public_border_group
    string    功能说明：中心还是边缘。公网IP池取值为center
  publicip_pool.shared
    boolean    功能说明：是否共享
  publicip_pool.is_common
    boolean    功能说明：是否公共池
  publicip_pool.tags.[N].key
    string    功能说明：键。同一资源的key值不能重复。
  publicip_pool.tags.[N].value
    string    功能说明：值列表。
  publicip_pool.enterprise_project_id
    string    功能说明：企业项目ID。最大长度36字节,带“-”连字符的UUID格式,或者是字符串“0”。创建弹性公网IP时,给弹性公网IP绑定企业项目ID。
  publicip_pool.allow_share_bandwidth_types.[N]
    array<string>    功能说明：表示此publicip可以加入的共享带宽类型列表，如果为空列表，则表示该
              publicip不能加入任何共享带宽
    约束：publicip只能加入到有该带宽类型的共享带宽中
  request_id
    string    本次请求的编号
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bandwidth_rule": {
    "admin_state_up": true,
    "bandwidth_id": "c7cf9045-bd79-4195-99ea-7194a20c2e48",
    "egress_guarented_size": "5,",
    "egress_size": "10,",
    "id": "c7cf9045-bd79-4195-99ea-7194a20c2e48",
    "name": "bandwidth_rule_2",
    "publicip_info": [
      {
        "ip_version": 4,
        "publicip_address": "161.x.x.9",
        "publicip_id": "6285e7be-fd9f-497c-bc2d-dd0bdea6efe0",
        "publicip_type": "5_bgp"
      }
    ]
  },
  "request_id": "4a06c169-cc67-4d94-a786-2d70ef09b100"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
