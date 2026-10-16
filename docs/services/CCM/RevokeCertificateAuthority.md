# RevokeCertificateAuthority

吊销子CA。
> 注：当不想填写吊销理由时，请求body体请置为"**{}**"，否则将会报错。

- 云服务：CCM（CCM）
- 接口版本：v1
- 请求方式：`POST /v1/private-certificate-authorities/{{ca_id}}/revoke`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --ca_id
    required    string    path    所要吊销的子CA ID。
  --reason
    optional    string    body    吊销理由，支持以下选项：
      - **UNSPECIFIED** : 吊销时未指定吊销原因，为默认值；
      - **KEY_COMPROMISE** : 证书密钥材料泄露；
      - **CERTIFICATE_AUTHORITY_COMPROMISE** : 颁发路径上，可能存在CA密钥材料泄露；
      - **AFFILIATION_CHANGED** : 证书中的主体或其他信息已经被改变；
      - **SUPERSEDED** : 此证书已被取代；
      - **CESSATION_OF_OPERATION** : 此证书或颁发路径中的实体已停止运营；
      - **CERTIFICATE_HOLD** : 该证书当前不应被视为有效，预计将来可能会生效；
      - **PRIVILEGE_WITHDRAWN** : 此证书不再具备其声明的属性的权限；
      - **ATTRIBUTE_AUTHORITY_COMPROMISE** : 担保此证书属性的机构可能已受到损害。
    > 当不想填写吊销理由时，请求body体请置为"{}"，否则将会报异常，默认值为UNSPECIFIED。
```

## 请求示例

```bash
hcloud CCM RevokeCertificateAuthority --cli-profile=profileName --ca_id=value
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
