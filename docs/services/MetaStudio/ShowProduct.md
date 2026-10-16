# ShowProduct

Show product

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/products/{{product_id}}`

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
  --product_id
    required    string    path    商品ID。
```

## 请求示例

1. 执行 `hcloud MetaStudio ShowProduct --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio ShowProduct --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "product_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud MetaStudio ShowProduct --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  product_id
    string    商品ID
  name
    string    商品名称
  description
    string    商品描述
  tags.[N]
    array<string>    标签。单个标签16字节，多个用逗号分隔，最多50个。
  cover.asset_id
    string    资产ID
  cover.cover_url
    string    封面图片路径。
  cover.thumbnail_url
    string    缩略图路径。
  text_list.[N].title
    string    文本标题
  text_list.[N].text
    string    文本
  asset_list.[N]
    array<string>    资产列表,仅支持图片、视频、音频资产
  create_time
    string    商品创建时间，格式遵循：RFC 3339。 例 “2020-07-30T10:43:17Z”。
  update_time
    string    商品更新时间，格式遵循：RFC 3339。 例 “2020-07-30T10:43:17Z”。
  state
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
  "create_time": "2021-09-30T10:43:17Z",
  "description": "会议产品",
  "name": "会议",
  "product_id": "24bad716-87b1-45e5-8912-6102f7693265",
  "state": "CREATING",
  "tags": [
    "华为"
  ],
  "update_time": "2021-10-30T12:30:35Z"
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
