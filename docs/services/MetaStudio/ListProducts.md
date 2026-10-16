# ListProducts

查询商品列表

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/products`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-App-UserId
    optional    string    header    第三方用户ID。不允许输入中文。
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
    
    格式为(YYYYMMDD'T'HHMMSS'Z')。
  --create_since
    optional    string    query    过滤创建时间>=输入时间的记录。
  --create_until
    optional    string    query    过滤创建时间<=输入时间的记录。
  --limit
    optional    integer    query    每页显示的条目数量。
  --name
    optional    string    query    按名称模糊查询。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询。
  --sort_dir
    optional    string    query    排序方式。
    * asc：升序
    * desc：降序
    
    默认asc升序。
  --sort_key
    optional    string    query    排序字段，支持的排序方式有：
    - 按创建时间排序：create_time
    - 按更新时间排序：update_time
    - 按资产排序：asset_order
  --state
    optional    string    query    根据状态查询。多个状态用英文逗号分隔。
    文件状态枚举:
      * ACTIVED：已激活
      * UNACTIVED：未激活
      * BLOCK：已冻结
      * DELETED：已删除
  --tag
    optional    string    query    按标签模糊查询。
```

## 请求示例

1. 执行 `hcloud MetaStudio ListProducts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio ListProducts --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "create_since": "value",
    "create_until": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "state": "value",
    "tag": "value"
  }
}
```

```bash
hcloud MetaStudio ListProducts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    **参数解释**：
    商品信息总数
  products.[N].product_id
    string    商品ID
  products.[N].name
    string    商品名称
  products.[N].description
    string    商品描述
  products.[N].tags.[N]
    array<string>    标签。单个标签16字节，多个用逗号分隔，最多50个。
  products.[N].cover.asset_id
    string    资产ID
  products.[N].cover.cover_url
    string    封面图片路径。
  products.[N].cover.thumbnail_url
    string    缩略图路径。
  products.[N].text_list.[N].title
    string    文本标题
  products.[N].text_list.[N].text
    string    文本
  products.[N].asset_list.[N]
    array<string>    资产列表,仅支持图片、视频、音频资产
  products.[N].create_time
    string    商品创建时间，格式遵循：RFC 3339。 例 “2020-07-30T10:43:17Z”。
  products.[N].update_time
    string    商品更新时间，格式遵循：RFC 3339。 例 “2020-07-30T10:43:17Z”。
  products.[N].state
    string    商品状态枚举
    * ACTIVED：已激活
    * UNACTIVED：未激活
    * BLOCK: 被冻结，商品不可用
    * DELETED：已删除
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "products": [
    {
      "create_time": "2021-09-30T10:43:17Z",
      "description": "会议",
      "name": "会议",
      "product_id": "24bad716-87b1-45e5-8912-6102f7693265",
      "state": "CREATING",
      "tags": [
        "华为"
      ],
      "update_time": "2021-10-30T12:30:35Z"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MSS.00000003",
  "error_msg": "Invalid parameter"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "MSS.00000004",
  "error_msg": "Internal Error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
