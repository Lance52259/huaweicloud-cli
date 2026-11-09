# EnableCertificateAuthorityCrl

启用当前CA的CRL。

- 云服务：CCM（CCM）
- 接口版本：v1
- 请求方式：`POST /v1/private-certificate-authorities/{{ca_id}}/crl/enable`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --ca_id
    required    string    path    所要启用CRL的CA证书ID。
  --obs_bucket_name
    required    string    body    OBS桶名称。
    > - 用户必须已创建委托授权，授予PCA服务对OBS的相关权限，具体参见本文档：**证书吊销处理>查看是否具有委托权限**、**证书吊销处理>创建委托**；
    > - 指定的OBS桶必须存在，否则将报错。
  --valid_days
    required    integer    body    CRL更新周期，单位为"天"。
  --crl_name
    optional    string    body    吊销列表文件名称。
    > 若用户不指定，系统将默认采用当前证书的父CA ID。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CCM EnableCertificateAuthorityCrl --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCM EnableCertificateAuthorityCrl --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "crl_name": "string",
    "obs_bucket_name": "pca-crl-1",
    "valid_days": 7
  },
  "path": {
    "ca_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CCM EnableCertificateAuthorityCrl --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
