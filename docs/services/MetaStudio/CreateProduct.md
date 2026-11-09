# CreateProduct

Create product

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/products`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud MetaStudio CreateProduct --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio CreateProduct --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "asset_list": [
      {
        "asset_id": "string",
        "asset_type": "IMAGE",
        "order": 0
      }
    ],
    "auto_active": true,
    "cover": {
      "asset_id": "string"
    },
    "description": "string",
    "name": "string",
    "tags": [
      {}
    ],
    "text_list": [
      {
        "text": "string",
        "title": "string"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MetaStudio CreateProduct --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
