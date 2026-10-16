# ListProjectTag

查询租户在指定Project中实例类型的所有资源标签集合
标签管理服务需要能够列出当前租户全部已使用的资源标签集合，为各服务Console打资源标签和过滤实例时提供标签联想功能

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/{{resource_type}}/tags`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_type
    required    string    path    资源类型
```

## 请求示例

```bash
hcloud SecMaster ListProjectTag/v1 --cli-profile=profileName --project_id=value --resource_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tags.[N].key
    string    键。最大长度128个unicode字符。 key不能为空。(搜索时不对此参数做字符集校验)，key不能为空或者空字符串，不能为空格，校验和使用之前先trim 前后半角空格。
  tags.[N].values.[N]
    array<string>    值列表。每个值最大长度255个unicode字符，校验和使用之前先trim 前后半角空格。
    value可为空数组但不可缺省。
    如果values为空列表，则表示any_value（查询任意value）。value之间为或的关系。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tags": [
    {
      "key": "res_name",
      "values": [
        "res_value"
      ]
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "SecMaster.20011001",
  "error_msg": "Parameter error."
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "SecMaster.20011001",
  "error_msg": "Parameter error."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "SecMaster.20011001",
  "error_msg": "Parameter error."
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "SecMaster.20011001",
  "error_msg": "Parameter error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "SecMaster.20011001",
  "error_msg": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
