# ImportCertificate

导入证书到CCM服务管理。

- 云服务：SCM（SCM）
- 接口版本：v3
- 请求方式：`POST /v3/scm/certificates/import`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud SCM ImportCertificate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SCM ImportCertificate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "certificate": "value",
    "certificate_chain": "value",
    "duplicate_check": true,
    "enc_certificate": "value",
    "enc_private_key": "value",
    "enterprise_project_id": "value",
    "name": "value",
    "private_key": "value"
  }
}
```

```bash
hcloud SCM ImportCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
