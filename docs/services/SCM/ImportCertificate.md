# ImportCertificate

导入证书到CCM服务管理。

- 云服务：SCM（SCM）
- 接口版本：v3
- 请求方式：`POST /v3/scm/certificates/import`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --certificate
    required    string    body    证书内容，可包含中间证书及根证书。若certificate_chain字段传入证书链，则该字段只取证书本身。回车换行需要使用转义字符\n或者\r\n替换。
  --name
    required    string    body    证书名称。字符长度为3~63位, 请输入英文字符，数字，下划线，中划线，英文句点。
  --private_key
    required    string    body    证书私钥。
    不能上传带有口令保护的私钥，回车换行需要使用转义字符\n或者\r\n替换。
  --certificate_chain
    optional    string    body    证书链，非必填，可通过certificate字段传入。回车换行需要使用转义字符\n或者\r\n替换。
  --duplicate_check
    optional    boolean    body    是否允许上传相同证书。
    - true：不同意上传相同证书。
    - false：同意上传相同证书。
  --enc_certificate
    optional    string    body    可选参数，国密证书的加密证书内容。回车换行需要使用转义字符\n或者\r\n替换。
  --enc_private_key
    optional    string    body    可选参数，国密证书的加密私钥。
    不能上传带有口令保护的私钥，回车换行需要使用转义字符\n或者\r\n替换。
  --enterprise_project_id
    optional    string    body    企业多项目ID。用户未开通企业多项目时，不需要输入该字段。 用户开通企业多项目时，查询资源可以输入该字段。 若用户不输入该字段，默认查询租户所有有权限的企业多项目下的资源。 此时“enterprise_project_id”取值为“all”。 若用户输入该字段，取值满足以下任一条件。
    - 取值为“all”
    - 取值为“0”
    - 满足正则匹配：“^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$”
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SCM ImportCertificate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SCM ImportCertificate --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "certificate": "string",
    "certificate_chain": "string",
    "duplicate_check": true,
    "enc_certificate": "string",
    "enc_private_key": "string",
    "enterprise_project_id": "string",
    "name": "string",
    "private_key": "string"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SCM ImportCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  certificate_id
    string    证书id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "certificate_id": "scs1600313391074"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
