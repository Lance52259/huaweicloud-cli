# AddKeystorePermission

添加文件权限

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`POST /v2/keystore/permission/add`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsBuild AddKeystorePermission --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsBuild AddKeystorePermission --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "can_absent": true,
    "delete": false,
    "keystore_id": "b1bed54ba70644c0a9b2b742eb060abe",
    "modify": true,
    "setting": true,
    "usage": false,
    "user_id": "acff697b7d424422a6f5d40453655678",
    "user_name": "codeci_participantcodeci_participant"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsBuild AddKeystorePermission --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
