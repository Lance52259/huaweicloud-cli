# AddKeystorePermission

添加文件权限

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`POST /v2/keystore/permission/add`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --can_absent
    required    boolean    body    是否可编辑
  --delete
    required    boolean    body    是否有删除权限
  --keystore_id
    required    string    body    文件密钥id
  --modify
    required    boolean    body    是否有修改权限
  --setting
    required    boolean    body    是否有设置权限
  --usage
    required    boolean    body    是否有使用权限
  --user_id
    required    string    body    用户ID
  --user_name
    required    string    body    用户名
```

## 请求示例

1. 执行 `hcloud CodeArtsBuild AddKeystorePermission --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsBuild AddKeystorePermission --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "can_absent": true,
    "delete": true,
    "keystore_id": "value",
    "modify": true,
    "setting": true,
    "usage": true,
    "user_id": "value",
    "user_name": "value"
  }
}
```

```bash
hcloud CodeArtsBuild AddKeystorePermission --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    状态
  error
    object    错误
  result
    string    结果
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": null,
  "result": "408280cf7a1f11efb818fa163ed0d7fd",
  "status": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
