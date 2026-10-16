# ImportCertificateAuthorityCertificate

导入CA证书，使用本接口需要满足以下条件：
  - （1）证书为“待激活”状态的从属CA；
  - （2）导入的证书体必须满足以下条件：
      - a、该证书被签发时的证书签名请求必须是从PCA系统中导出；
      - b、其证书链虽然允许不上传，但后期若想要导出完整的证书链，应导入完整的证书链；
      - c、证书体与证书链必须为PEM编码。

- 云服务：CCM（CCM）
- 接口版本：v1
- 请求方式：`POST /v1/private-certificate-authorities/{{ca_id}}/import`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --ca_id
    required    string    path    所要导入的CA证书ID。
  --certificate
    required    string    body    证书内容。
  --certificate_chain
    optional    string    body    证书链内容。
```

## 请求示例

```bash
hcloud CCM ImportCertificateAuthorityCertificate --cli-profile=profileName --ca_id=value --certificate=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
