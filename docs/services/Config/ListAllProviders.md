# ListAllProviders

查询所有已对接Config的云服务、资源。

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`GET /v1/resource-manager/domains/{{domain_id}}/all-providers`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    选择接口返回的信息的语言，默认为"zh-cn"中文
  --domain_id
    required    string    path    帐号ID
  --limit
    optional    integer    query    最大的返回数量
  --offset
    optional    integer    query    分页偏移
```

## 请求示例

1. 执行 `hcloud Config ListAllProviders --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config ListAllProviders --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud Config ListAllProviders --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
          "regions": null,
          "track": "tracked"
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
          "regions": null,
          "track": "tracked"
        },
        {
          "console_detail_url": "#/vpc/vpcmanager/shareBandwidth?bandwidthId={id}",
          "console_endpoint_id": "vpc",
          "console_list_url": "#/vpc/vpcmanager/shareBandwidth",
          "display_name": "共享带宽",
          "global": false,
          "name": "bandwidths",
          "regions": null,
          "track": "tracked"
        },
        {
          "console_detail_url": "#/vpc/vpcmanager/sgDetail/sgRules?instanceId={id}",
          "console_endpoint_id": "vpc",
          "console_list_url": "#/secGroups",
          "display_name": "安全组",
          "global": false,
          "name": "securityGroups",
          "regions": null,
          "track": "tracked"
        },
        {
          "console_detail_url": "#/vpc/vpcmanager/eipDetailNew?eipId={id}",
          "console_endpoint_id": "vpc",
          "console_list_url": "#/vpc/vpcmanager/eips",
          "display_name": "弹性公网IP",
          "global": false,
          "name": "publicips",
          "regions": null,
          "track": "tracked"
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
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
