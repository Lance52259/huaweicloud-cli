# ShowApplicationDependentResources

根据应用Id获取依赖元数据资源

- 云服务：DevStar（DevStar）
- 接口版本：v1
- 请求方式：`GET /v3/applications/{{application_id}}/dependent-resources`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言类型 中文:zh-cn 英文:en-us
  --application_id
    required    string    path    应用id
  --limit
    optional    integer    query    每页显示的条目数量
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询
```

## 请求示例

1. 执行 `hcloud DevStar ShowApplicationDependentResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DevStar ShowApplicationDependentResources --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "application_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud DevStar ShowApplicationDependentResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  dependent_services.[N].name
    string    云服务名称。
  dependent_services.[N].description
    string    描述。
  dependent_services.[N].home_link
    string    首页链接。
  dependent_services.[N].subscribe_link
    string    开通链接。
  dependent_services.[N].subscribe_guide
    string    开通指导。
  dependent_services.[N].type
    string    服务类型。
  dependent_services.[N].reference_price
    string    参考价格。
  dependent_services.[N].price_details_link
    string    价格详情链接。
  dependent_services.[N].specifications
    object    规格,例如: {"cpu" : "0.5","ram" : 1GB}。
  count
    integer    资源总个数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "dependent_services": [
    {
      "description": "对象存储服务 OBS",
      "home_link": "https://www.huaweicloud.com/product/obs.html",
      "name": "OBS",
      "price_details_link": "https://support.huaweicloud.com/productdesc-obs/obs_03_0211.html",
      "specifications": [
        {
          "cpu": "0.5"
        },
        {
          "ram": "1GB"
        }
      ],
      "subscribe_link": "https://www.huaweicloud.com/product/obs.html",
      "type": "存储"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DEVSTAR.1001",
  "error_msg": "application_id : 非法参数"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000001",
  "error_msg": "未识别到用户认证信息"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "DEVSTAR.1034",
  "error_msg": "无操作权限"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "DEVSTAR.1037",
  "error_msg": "应用不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
