# ListProductsV4

查询云服务列表
- 区分有数据的云服务和无数据的云服务
- 如果online_cli=true，返回cli上线的云服务列表
- 如果base=true，只显示产品基本属性

- 云服务：APIExplorer（APIExplorer）
- 接口版本：v1
- 请求方式：`GET /v4/products`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言类型 中文:zh-cn 英文:en-us
  --base
    optional    boolean    query    true只显示产品基本属性(不包含产品api相关属性),false显示产品所有属性
  --online_cli
    optional    boolean    query    true为只获取已经上线cli的云服务，false为获取全量云服务
```

## 请求示例

```bash
hcloud APIExplorer ListProductsV4 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  groups.[N].id
    string    分类ID
  groups.[N].name
    string    云服务类型
  groups.[N].products.[N].name
    string    云服务名称
  groups.[N].products.[N].productshort
    string    云服务简称
  groups.[N].products.[N].alias
    string    切换后的云服务简称
  groups.[N].products.[N].link
    string    产品详情页链接
  groups.[N].products.[N].has_data
    boolean    是否有数据
  groups.[N].products.[N].api_count
    integer    该云服务发布的api数
  groups.[N].products.[N].is_global
    boolean    是否是全局云服务
  groups.[N].products.[N].is_recommend
    boolean    是否是推荐的云服务
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "groups": [
    {
      "name": "计算",
      "products": [
        {
          "has_data": true,
          "link": "/product/ecs.html",
          "name": "弹性云服务器",
          "productshort": "ECS"
        }
      ]
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIEXPLORER.1036",
  "error_msg": "query product list failed"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "Token expired."
}
```

## 常见错误码

该云服务暂无内置错误码数据。
