# ShowBlockchainFlavors

查询服务联盟链规格信息

- 云服务：BCS（BCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/blockchains/flavors`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    取值范围(0,1000]，默认值为1000。用于限制本次返回的结果数据条数。
  --offset
    optional    integer    query    分页查询起始位置，为非负整数。
```

## 请求示例

```bash
hcloud BCS ShowBlockchainFlavors --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  enterprise_spec.org_peer_max_num
    integer    单个组织支持的最大peer节点数量
  enterprise_spec.orderer_max_num
    integer    单个联盟链支持的最大order节点数量
  enterprise_spec.member_max_num
    integer    单个联盟链支持的最大租户数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "enterprise_spec": {
    "member_max_num": 50,
    "orderer_max_num": 10,
    "org_peer_max_num": 5
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "BCS.4006005",
  "error_msg": "keyType error, keyType: blok not supported"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "BCS.4010401",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "BCS.4030403",
  "error_msg": "No permissions to request this method"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "BCS.4040404",
  "error_msg": "Not Found:the url is not found"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "BCS.5000500",
  "error_msg": "Internal Server Error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
