# UploadCsr

上传CSR。

- 云服务：SCM（SCM）
- 接口版本：v3
- 请求方式：`POST /v3/scm/csr/upload`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --csr
    required    string    body    证书CSR文件。
  --name
    required    string    body    自定义CSR名称。
  --private_key
    optional    string    body    证书私钥文件。
```

## 请求示例

```bash
hcloud SCM UploadCsr --cli-profile=profileName --csr=value --name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    CSR的ID。
  name
    string    自定义CSR名称。
  create_time
    integer    CSR创建时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": 1685325399000,
  "id": "474a519e2c884c34a2d01033a6493b3c",
  "name": "xxxx"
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
