# ListGroups

根据产品短名，获取该产品的所有分组信息

- 云服务：APIExplorer（APIExplorer）
- 接口版本：v1
- 请求方式：`GET /v1/groups`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言类型 中文:zh-cn 英文:en-us
  --productshort
    required    string    query    产品短名
  --limit
    optional    integer    query    每页显示的条目数量
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询
```

## 请求示例

1. 执行 `hcloud APIExplorer ListGroups --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIExplorer ListGroups --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "productshort": "value"
  }
}
```

```bash
hcloud APIExplorer ListGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数
  groups.[N].region_id
    string    regionId
  groups.[N].group_id
    string    分组id
  groups.[N].domain_url
    string    分组域名
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 120,
  "groups": [
    {
      "domain_url": "cdn.cn-north-7.myhuaweicloud.com",
      "group_id": "5653398613e24c8d8eb4c6e813d3fc85",
      "region_id": "cn-north-7"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIEXPLORER.1000",
  "error_msg": "The system is busy. Please try again later"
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
