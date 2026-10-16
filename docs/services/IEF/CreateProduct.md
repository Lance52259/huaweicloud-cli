# CreateProduct

创建批量节点注册作业。接口调用成功后，您可以将响应消息体中product.package字段使用base64解码成tar.gz产品证书文件，并在控制台下载边缘注册软件edge-register和edge-installer，使用该产品证书批量纳管边缘节点。

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/productmgr/products`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    optional    string    header    铂金版实例ID，专业版实例为空值
  --product.name
    required    string    body    产品名称，允许输入小写字母，数字，中划线，不能以中划线开头或结尾，最大长度为26位
  --product.attributes.{*}.metadata.type
    optional    string    body    产品属性值类型
  --product.attributes.{*}.value
    optional    string    body    产品属性值
  --product.description
    optional    string    body    产品描述
  --product.tags.[N].key
    optional    string    body    节点属性的key值，长度取值范围为1~128， 仅允许大小写英文字母、数字、下划线、中划线
  --product.tags.[N].value
    optional    string    body    节点属性的value值，长度取值范围为1~256， 仅允许大小写英文字母、数字、下划线、中划线
```

## 请求示例

1. 执行 `hcloud IEF CreateProduct --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEF CreateProduct --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "product": {
      "attributes": {
        "{*}": {
          "metadata": {
            "type": "value"
          },
          "value": "value"
        }
      },
      "description": "value",
      "name": "value",
      "tags": [
        {
          "key": "value",
          "value": "value"
        }
      ]
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud IEF CreateProduct --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  product.id
    string    产品id
  product.name
    string    产品名称
  product.description
    string    产品描述
  product.attributes.{*}.value
    string    产品属性值
  product.attributes.{*}.metadata.type
    string    产品属性值类型
  product.project_id
    string    产品所属账号的项目ID
  product.created_at
    integer    产品创建时间戳
  product.tags.[N].key
    string    节点属性的key值，长度取值范围为1~128， 仅允许大小写英文字母、数字、下划线、中划线
  product.tags.[N].value
    string    节点属性的value值，长度取值范围为1~256， 仅允许大小写英文字母、数字、下划线、中划线
  product.private_key
    string    产品私钥
  product.certificate
    string    产品证书
  product.ca
    string    产品根证书
  product.package
    string    将产品证书文件certificate/ca/private_key打成.tar.gz包后用base64编码的字符串。
    使用时请使用base64解码成.tar.gz包。
  product.identifier
    string    产品使用token注册时的凭证
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "product": {
    "attributes": {},
    "ca": "",
    "certificate": "",
    "created_at": 1667214079,
    "description": "",
    "id": "52b7e862-7b86-4b4d-b805-f580c4a25b0b",
    "name": "a",
    "package": "",
    "private_key": "",
    "project_id": "ed202955e111444e8ced21a1bd75fc59"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
