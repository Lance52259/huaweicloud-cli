# ShowProductDetail

查询批量节点注册作业详情。该接口无法查询产品证书文件

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/productmgr/products/{{product_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    optional    string    header    铂金版实例ID，专业版实例为空值
  --product_id
    required    string    path    批量节点注册作业ID
```

## 请求示例

```bash
hcloud IEF ShowProductDetail --cli-profile=profileName --project_id=value --product_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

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
    integer    产品创建时间
  product.tags.[N].key
    string    节点属性的key值，长度取值范围为1~128， 仅允许大小写英文字母、数字、下划线、中划线
  product.tags.[N].value
    string    节点属性的value值，长度取值范围为1~256， 仅允许大小写英文字母、数字、下划线、中划线
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "product": {
    "attributes": {},
    "created_at": 1667214079,
    "description": "",
    "id": "52b7e862-7b86-4b4d-b805-f580c4a25b0b",
    "name": "a",
    "project_id": "ed202955e111444e8ced21a1bd75fc59"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
