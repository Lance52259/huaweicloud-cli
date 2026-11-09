# ListAllProviders

查询所有已对接RC的云服务、资源。

- 云服务：RC（RC）
- 接口版本：v1
- 请求方式：`GET /v1/resource-center/all-providers`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Language
    optional    string    header    选择接口返回的信息的语言，默认为"zh-cn"中文
  --limit
    optional    integer    query    最大的返回数量
  --offset
    optional    integer    query    分页偏移
```

## 请求示例

```bash
hcloud RC ListAllProviders --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resource_providers.[N].provider
    string    云服务名称
  resource_providers.[N].display_name
    string    云服务显示名称，可以通过请求Header中的'X-Language'设置语言
  resource_providers.[N].category_display_name
    string    云服务类别显示名称，可以通过请求Header中的'X-Language'设置语言
  resource_providers.[N].resource_types.[N].name
    string    资源类型名称
  resource_providers.[N].resource_types.[N].display_name
    string    资源类型显示名称，可以通过请求中 'X-Language'设置语言
  resource_providers.[N].resource_types.[N].global
    boolean    是否是全局类型的资源
  resource_providers.[N].resource_types.[N].regions.[N]
    array<string>    regionId
  resource_providers.[N].resource_types.[N].console_endpoint_id
    string    console终端id
  resource_providers.[N].resource_types.[N].console_list_url
    string    console列表页地址
  resource_providers.[N].resource_types.[N].console_detail_url
    string    console详情页地址
  total_count
    integer    当前支持的云服务总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resource_providers": [
    {
      "category_display_name": "计算",
      "display_name": "弹性云服务器 ECS",
      "provider": "ecs",
      "resource_types": [
        {
          "console_detail_url": "#/ecs/manager/ecsDetail?instanceId={id}",
          "console_endpoint_id": "ecm",
          "console_list_url": "#/ecs/manager/vmList",
          "display_name": "云服务器",
          "global": false,
          "name": "cloudservers",
          "regions": null
        }
      ]
    },
    {
      "category_display_name": "网络",
      "display_name": "虚拟私有云 VPC",
      "provider": "vpc",
      "resource_types": [
        {
          "console_detail_url": "#/vpc/vpcmanager/vpcDetail/subnets?vpcId={id}",
          "console_endpoint_id": "vpc",
          "console_list_url": "#/vpcs",
          "display_name": "虚拟私有云",
          "global": false,
          "name": "vpcs",
          "regions": null
        },
        {
          "console_detail_url": "#/vpc/vpcmanager/shareBandwidth?bandwidthId={id}",
          "console_endpoint_id": "vpc",
          "console_list_url": "#/vpc/vpcmanager/shareBandwidth",
          "display_name": "共享带宽",
          "global": false,
          "name": "bandwidths",
          "regions": null
        },
        {
          "console_detail_url": "#/vpc/vpcmanager/sgDetail/sgRules?instanceId={id}",
          "console_endpoint_id": "vpc",
          "console_list_url": "#/secGroups",
          "display_name": "安全组",
          "global": false,
          "name": "securityGroups",
          "regions": null
        },
        {
          "console_detail_url": "#/vpc/vpcmanager/eipDetailNew?eipId={id}",
          "console_endpoint_id": "vpc",
          "console_list_url": "#/vpc/vpcmanager/eips",
          "display_name": "弹性公网IP",
          "global": false,
          "name": "publicips",
          "regions": null
        }
      ]
    }
  ],
  "total_count": 2
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
