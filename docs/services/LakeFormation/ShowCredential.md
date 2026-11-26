# ShowCredential

获取临时密钥和securityToken，失效时间大于等于1小时，请在1小时内更新

- 云服务：LakeFormation（LakeFormation）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/instances/{{instance_id}}/credential`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    LakeFormation实例ID。创建实例时自动生成。例如：2180518f-42b8-4947-b20b-adfc53981a25。
  --groups.[N]
    optional    array<string>    body    用户组
  --location
    optional    string    body    OBS路径（可选），用于指定获取临时AKSK访问的对象路径，仅支持并行文件系统（PFS）桶，不支持对象桶。格式：obs://桶名/对象键
  --roles.[N]
    optional    array<string>    body    角色
  --user_names.[N]
    optional    array<string>    body    IAM用户
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud LakeFormation ShowCredential --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LakeFormation ShowCredential --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "groups": [
      {}
    ],
    "location": "string",
    "roles": [
      {}
    ],
    "user_names": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud LakeFormation ShowCredential --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  access
    string    AK。Access Key,是用来标识用户身份的访问密钥。
  secret
    string    SK。Secret Key,用来对访问密钥进行加密签名,以验证身份。
  security_token
    string    security_token是将所获的AK、SK等信息进行加密后的字符串
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "access": "ABC***123",
  "secret": "ABC***123",
  "security_token": "abc***000"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "common.01000001",
  "error_msg": "failed to read http request, please check your input, code: 400, reason: Type mismatch., cause: TypeMismatchException"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error": {
    "code": "403",
    "error_code": null,
    "error_msg": null,
    "message": "X-Auth-Token is invalid in the request",
    "title": "Forbidden"
  },
  "error_code": "403",
  "error_msg": "X-Auth-Token is invalid in the request",
  "title": "Forbidden"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "common.01000001",
  "error_msg": "response status exception, code: 404"
}
```
### 错误响应示例（HTTP 408）

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "common.00000500",
  "error_msg": "internal error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
