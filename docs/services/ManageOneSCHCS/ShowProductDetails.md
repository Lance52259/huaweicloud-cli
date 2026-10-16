# ShowProductDetails

查询产品详情没有角色限制。


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/product/v3.0/products/detail/{{product_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    操作发生时的语言环境，中文是zh-cn，英文是en-us。
  --product_id
    required    string    path    产品ID。
```

## 请求示例

```bash
hcloud ManageOneSCHCS ShowProductDetails --cli-profile=profileName --product_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "catalog_id": "12345",
  "create_time": 1516840406000,
  "create_user_id": "71d8fc31f7a5489f86fb1bb5e3cb2858",
  "create_vdc_id": "all",
  "deletable_status": "normal",
  "description": "{\"zh_CN\":\"11111\",\"en_US\":\"11111\"}",
  "icon_id": "defaulticonVPC",
  "is_default": false,
  "name": "{\"en_US\":\"user-product\",\"zh_CN\":\"product\"}",
  "params": "{\"ntp_server1\": {\"ip\":\"\"}",
  "product_id": "ba026ede71354f58aa4ac6213e84ebc3",
  "publish_status": "draft",
  "region_id": "region1",
  "service_type": "vpc"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
