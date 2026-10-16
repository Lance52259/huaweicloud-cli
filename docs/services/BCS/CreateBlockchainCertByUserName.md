# CreateBlockchainCertByUserName

通过用户名生成指定服务实例组织用户证书

- 云服务：BCS（BCS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/blockchains/{{blockchain_id}}/orgs/{{org_name}}/usercert/{{user_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --blockchain_id
    required    string    path    blockchainID
  --org_name
    required    string    path    peer组织名称
  --user_name
    required    string    path    用户名称，字符串长度4-24，仅支持小写字母和数字，以小写字母开头
  --security_mode
    optional    boolean    body    生成证书的安全模式：
    true：安全模式（证书由系统托管，每个用户名只能生成一个证书，每个组织生成上限100个）
    false：非安全模式（证书由用户自己保障，不限制生成数量）
```

## 请求示例

1. 执行 `hcloud BCS CreateBlockchainCertByUserName --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCS CreateBlockchainCertByUserName --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "security_mode": true
  },
  "path": {
    "blockchain_id": "value",
    "org_name": "value",
    "project_id": "value",
    "user_name": "value"
  }
}
```

```bash
hcloud BCS CreateBlockchainCertByUserName --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
        -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": "success"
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
