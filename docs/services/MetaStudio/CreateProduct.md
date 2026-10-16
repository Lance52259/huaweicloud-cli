# CreateProduct

Create product

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/products`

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
  --name
    required    string    body    商品名称
  --asset_list.[N].asset_id
    optional    string    body    资产ID
  --asset_list.[N].asset_type
    optional    string    body    资产类型
    * IMAGE：图片
    * VIDEO：视频
    * AUDIO：音频
  --asset_list.[N].order
    optional    integer    body    **参数解释**：
    资产次序。不设置或者0表示按照加入时间先后排序。业务上将次序最靠前的图片设置为商品封面。
  --auto_active
    optional    boolean    body    **参数解释**：
    自动激活商品
  --cover.asset_id
    optional    string    body    资产ID
  --description
    optional    string    body    商品描述
  --tags.[N]
    optional    array<string>    body    标签。单个标签16字节，多个用逗号分隔，最多50个。
  --text_list.[N].text
    optional    string    body    文本
  --text_list.[N].title
    optional    string    body    文本标题
```

## 请求示例

1. 执行 `hcloud MetaStudio CreateProduct --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio CreateProduct --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "asset_list": [
      {
        "asset_id": "value",
        "asset_type": "value",
        "order": 1
      }
    ],
    "auto_active": true,
    "cover": {
      "asset_id": "value"
    },
    "description": "value",
    "name": "value",
    "tags": [
      {}
    ],
    "text_list": [
      {
        "text": "value",
        "title": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud MetaStudio CreateProduct --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  product_id
    string    商品ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "product_id": "24bad716-87b1-45e5-8912-6102f7693265"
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
