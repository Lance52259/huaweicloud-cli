# ListApplyProducts

查询可申请的产品列表，没有角色限制，系统正常的用户都有权限查看。
对于上级VDC给下级VDC授权的资源空间：
1. 由于可申请的服务是和vdc关联的，对于上级给下级VDC授权的资源空间，在查询可申请产品列表时，查询的是创建该资源空间的vdc所上线的可申请的服务列表，所以下级vdc在该资源空间上线的服务，在可申请产品列表页面是不可见的;
2. 同时由于该产品是下级VDC上线的，所以创建该资源空间的VDC也不可见。只有下级VDC在该region下创建出自己的资源空间后，可申请的产品列表才可见下级VDC上线的服务。


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/product/v3.0/apply/products`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    操作发生时的语言环境，中文是zh-cn，英文是en-us。
  --limit
    required    string    query    页数。范围1~999
  --service_type
    required    string    query    服务类型。
  --start
    required    string    query    页码。范围1~999999
  --filter_key
    optional    string    query    The Filter Key。产品规格params参数过滤key,具体值由params中json参数中的的key决定，例如：flavor_id、os_type、cpu等。
  --filter_values
    optional    string    query    The Filter Values。产品规格params参数过滤value与filter_key相对。例如：flavor_id1,flavor_id2
  --is_jumpaddress
    optional    string    query    是否需要跳转地址, true:需要跳转，false:不需要。
  --name
    optional    string    query    产品名称。
  --product_id
    optional    string    query    产品ID。
  --product_type
    optional    string    query    产品类型。
  --project_id
    optional    string    query    Project ID。
  --region_id
    optional    string    query    产品所属的regionId。
  --resource_pool_condition
    optional    string    query    资源池相关的查询参数，用平铺的json字符串表示。例如 [{"resourcePoolId":"resourcepoolId1","azIdList":["azId1","azId2"]}]
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListApplyProducts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListApplyProducts --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "filter_key": "value",
    "filter_values": "value",
    "is_jumpaddress": "value",
    "limit": "value",
    "name": "value",
    "product_id": "value",
    "product_type": "value",
    "project_id": "value",
    "region_id": "value",
    "resource_pool_condition": "value",
    "service_type": "value",
    "start": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListApplyProducts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "products": [
    {
      "catalog_id": "catalogId1",
      "create_time": 1516244963000,
      "create_user_id": "user1",
      "create_vdc_id": "all",
      "deletable_status": "normal",
      "description": "{\"zh_CN\":\"2222\",\"en_US\":\"2222\"}",
      "icon_id": "iconId1",
      "is_default": true,
      "name": "{\"zh_CN\":\"ECSproductxxxxxx2\",\"en_US\":\"productECS2\"}",
      "params": "{\"ntp_server1\": {\"ip\":\"\"}}",
      "product_id": "2",
      "publish_status": "publish",
      "region_id": "region1",
      "service_type": "ecs"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
