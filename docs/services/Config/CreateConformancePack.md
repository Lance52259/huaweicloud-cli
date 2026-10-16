# CreateConformancePack

创建新的合规规则包。

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`POST /v1/resource-manager/domains/{{domain_id}}/conformance-packs`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    合规包信息语言，默认为"en-us"英文
  --domain_id
    required    string    path    帐号ID
  --name
    required    string    body    合规规则包名称。
  --agency_name
    optional    string    body    委托名称，该委托需要授权云服务ResourceFormation调用Config服务的合规规则的创建、更新、删除接口。
  --template_body
    optional    string    body    自定义合规包内容。
  --template_key
    optional    string    body    预定义合规包模板名称。
  --template_uri
    optional    string    body    合规包模板OBS地址。
  --vars_structure.[N].var_key
    optional    string    body    参数名称。
  --vars_structure.[N].var_value
    optional    object    body    参数的值。
```

## 请求示例

1. 执行 `hcloud Config CreateConformancePack --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config CreateConformancePack --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agency_name": "value",
    "name": "value",
    "template_body": "value",
    "template_key": "value",
    "template_uri": "value",
    "vars_structure": [
      {
        "var_key": "value",
        "var_value": "value"
      }
    ]
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud Config CreateConformancePack --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": "2023-02-28T09:39:19Z",
  "deployment_id": "deployment_id_1234",
  "error_message": "policy assignments exceed quota",
  "id": "a0123456789",
  "name": "conformance_pack_name-e35r",
  "stack_id": "stack-id-1234",
  "stack_name": "stack-name-1234",
  "status": "CREATE_FAILED",
  "updated_at": "2023-02-28T09:39:19Z",
  "vars_structure": [
    {
      "var_key": "test",
      "var_value": "test"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
