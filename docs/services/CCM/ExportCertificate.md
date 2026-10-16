# ExportCertificate

导出证书。
  - 国际算法
    - 选择是否压缩时，分以下两种情况：
      - is_compressed为true时，返回文件压缩包，命名为：证书名称_type字段小写字母.zip，如”test_apache.zip“。
        - 系统生成密钥签发证书
          - type = "**APACHE**"时，压缩包中包含三个文件：**server.key**（密钥文件，内容为PEM格式，若导出证书时设置密码，则为加密后的私钥）、**chain.crt**（证书链，内容为PEM格式）、**server.crt**（证书，内容为PEM格式）；
          - type = "**IIS**"时，压缩包中包含两个文件：**keystorePass.txt**（keystore口令，若导出证书时设置密码，则无此密码文件）、**server.pfx**（PFX证书，证书与证书链包含在同一个文件）；
          - type = "**NGINX**"时，压缩包中包含两个文件：**server.key**（密钥文件，内容为PEM格式，若导出证书时设置密码，则为加密后的私钥）、**server.crt**（内容为PEM格式，证书与证书链包含在同一个文件）；
          - type = "**TOMCAT**"时，压缩包中包含两个文件：**keystorePass.txt**（keystore口令，若导出证书时设置密码，则无此密码文件）、**server.jks**（JKX证书，证书与证书链包含在同一个文件）；
          - type = "**OTHER**"时，压缩包中包含三个文件：**server.key**（密钥文件，内容为PEM格式，若导出证书时设置密码，则为加密后的私钥）、**chain.pem**（证书链）、**server.pem**（证书）。
        - 导入CSR签发证书
          - type = "**APACHE**"或"**IIS**"或"**TOMCAT**"时，压缩包中包含两个文件：**chain.crt**（证书链，内容为PEM格式）、**server.crt**（证书，内容为PEM格式）；
          - type = "**NGINX**"时，压缩包中包含一个文件：**server.crt**（证书，内容为PEM格式）；
          - type = "**OTHER**"时，压缩包中包含两个文件：**chain.pem**（证书链，内容为PEM格式）、**cert.pem**（证书，内容为PEM格式）。
      - is_compressed为false时，返回json格式，返回的具体参数如下：
        - 系统生成密钥签发证书
          - type = "**APACHE**"或"**NGINX**"或"**OTHER**"时，返回参数如下：
            - **certificate**（证书内容，PEM格式）；
            - **certificate_chain**（证书链，PEM格式）；
            - **private_key**（证书私钥，PEM格式，若导出证书时设置密码，则为加密后的私钥）；
          - type = "**IIS**"或"**TOMCAT**"时，暂时未定义。
        - 导入CSR签发证书
          - type = "**APACHE**"或"**NGINX**"或"**IIS**"或"**TOMCAT**"或"**OTHER**"时，返回参数如下：
            - **certificate**（证书内容，PEM格式）；
            - **certificate_chain**（证书链，PEM格式）；
  - 国密算法（中国站）
    - 选择是否压缩和是否国密标准时，分以下四种情况：
      - is_compressed为true、is_sm_standard为true时，返回文件压缩包，命名为：证书名称_type字段小写字母.zip，如”test_apache.zip“。
        - 系统生成密钥签发证书
          - type = "**APACHE**"或"**IIS**"或"**NGINX**"或"**TOMCAT**"时，暂时未定义；
          - type = "**OTHER**"时，压缩包中包含六个文件：**chain.pem**（证书链，内容为PEM格式）、**signCert.key**（签名证书密钥文件，内容为PEM格式，若导出证书时设置密码，则为加密后的私钥）、**signCert.pem**（签名证书，内容为PEM格式）、**encSm2EnvelopedKey.key**（加密证书的国密GMT0009标准规范数字信封文件，内容为BASE64编码）、**signedAndEnvelopedData.key**（加密证书的国密GMT0010标准规范数字信封文件，内容为BASE64编码）、**encCert.pem**（加密证书，内容为PEM格式）。
        - 导入CSR签发证书
          - type = "**APACHE**"或"**IIS**"或"**NGINX**"或"**TOMCAT**"时，暂时未定义；
          - type = "**OTHER**"时，压缩包中包含五个文件：**chain.pem**（证书链，内容为PEM格式）、**signCert.pem**（签名证书，内容为PEM格式）、**encSm2EnvelopedKey.key**（加密证书的国密GMT0009标准规范数字信封文件，内容为BASE64编码）、**signedAndEnvelopedData.key**（加密证书的国密GMT0010标准规范数字信封文件，内容为BASE64编码）、**encCert.pem**（加密证书，内容为PEM格式）。
      - is_compressed为true、is_sm_standard为false时，返回文件压缩包，命名为：证书名称_type字段小写字母.zip，如”test_apache.zip“。
        - 系统生成密钥签发证书
          - type = "**APACHE**"或"**IIS**"或"**NGINX**"或"**TOMCAT**"时，暂时未定义；
          - type = "**OTHER**"时，压缩包中包含五个文件：**chain.pem**（证书链，内容为PEM格式）、**signCert.key**（签名证书密钥文件，内容为PEM格式，若导出证书时设置密码，则为加密后的私钥）、**signCert.pem**（签名证书，内容为PEM格式）、**encCert.key**（加密证书密钥文件，内容为PEM格式，若导出证书时设置密码，则为加密后的私钥）、**encCert.pem**（加密证书，内容为PEM格式）。
        - 导入CSR签发证书
          - type = "**APACHE**"或"**IIS**"或"**NGINX**"或"**TOMCAT**"时，暂时未定义；
          - type = "**OTHER**"时，压缩包中包含四个文件：**chain.pem**（证书链，内容为PEM格式）、**signCert.pem**（签名证书，内容为PEM格式）、**encCert.key**（加密证书密钥文件，内容为PEM格式）、**encCert.pem**（加密证书，内容为PEM格式）。
      - is_compressed为false、is_sm_standard为true时，返回json格式，返回的具体参数如下：
        - 系统生成密钥签发证书
          - type = "**APACHE**"或"**IIS**"或"**NGINX**"或"**TOMCAT**"时，暂时未定义；
          - type = "**OTHER**"时，返回参数如下：
            - **certificate_chain**（证书链，PEM格式）；
            - **certificate**（签名证书内容，PEM格式）；
            - **private_key**（签名证书私钥，PEM格式，若导出证书时设置密码，则为加密后的私钥）；
            - **enc_certificate**（加密证书内容，PEM格式）；
            - **enc_sm2_enveloped_key**（加密证书的国密GMT0009标准规范数字信封文件，BASE64编码）；
            - **signed_and_enveloped_data**（加密证书的国密GMT0010标准规范数字信封文件，BASE64编码）。
        - 导入CSR签发证书
          - type = "**APACHE**"或"**IIS**"或"**NGINX**"或"**TOMCAT**"时，暂时未定义；
          - type = "**OTHER**"时，返回参数如下：
            - **certificate_chain**（证书链，PEM格式）；
            - **certificate**（签名证书内容，PEM格式）；
            - **enc_certificate**（加密证书内容，PEM格式）；
            - **enc_sm2_enveloped_key**（加密证书的国密GMT0009标准规范数字信封文件，BASE64编码）；
            - **signed_and_enveloped_data**（加密证书的国密GMT0010标准规范数字信封文件，BASE64编码）。
      - is_compressed为false、is_sm_standard为false时，返回json格式，返回的具体参数如下：
        - 系统生成密钥签发证书
          - type = "**APACHE**"或"**IIS**"或"**NGINX**"或"**TOMCAT**"时，暂时未定义；
          - type = "**OTHER**"时，返回参数如下：
            - **certificate_chain**（证书链，PEM格式）；
            - **certificate**（签名证书内容，PEM格式）；
            - **private_key**（签名证书私钥，PEM格式，若导出证书时设置密码，则为加密后的私钥）；
            - **enc_certificate**（加密证书内容，PEM格式）；
            - **enc_private_key**（加密证书私钥，PEM格式，若导出证书时设置密码，则为加密后的私钥）。
        - 导入CSR签发证书
          - type = "**APACHE**"或"**IIS**"或"**NGINX**"或"**TOMCAT**"时，暂时未定义；
          - type = "**OTHER**"时，返回参数如下：
            - **certificate_chain**（证书链，PEM格式）；
            - **certificate**（签名证书内容，PEM格式）；
            - **enc_certificate**（加密证书内容，PEM格式）；
            - **enc_private_key**（加密证书私钥，PEM格式）。
> 只有当证书状态为“已签发”时，可进行导出操作。

- 云服务：CCM（CCM）
- 接口版本：v1
- 请求方式：`POST /v1/private-certificates/{{certificate_id}}/export`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --certificate_id
    required    string    path    所要导出的私有证书ID。
  --is_compressed
    required    string    body    是否压缩。
      - **true**
      - **false**
  --type
    required    string    body    根据服务器类型选择下载证书的形式，支持以下五种类型：
      - **APACHE** : apache服务器推荐使用此参数；
      - **NGINX** : nginx服务器推荐使用此参数；
      - **IIS** : windows服务器推荐使用此参数；
      - **TOMCAT** : tomcat服务器推荐使用此参数；
      - **OTHER** : 下载PEM格式证书，推荐使用此参数。
  --is_sm_standard
    optional    string    body    是否国密GMT0009标准规范和国密GMT0010标准规范。当证书算法为SM2时传入才有效，若不传入，则默认为false。
      - **true**
      - **false**
  --password
    optional    string    body    设置用于加密私钥的密码。支持使用英文大小写字母、数字、特殊字符（例如,.+-_#）等。最大长度为32字节，若不传入，则默认不使用加密导出。
```

## 请求示例

1. 执行 `hcloud CCM ExportCertificate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCM ExportCertificate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "is_compressed": "value",
    "is_sm_standard": "value",
    "password": "value",
    "type": "value"
  },
  "path": {
    "certificate_id": "value"
  }
}
```

```bash
hcloud CCM ExportCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  private_key
    string    私钥内容。
  certificate
    string    证书内容。
  certificate_chain
    string    证书链内容。
  enc_certificate
    string    加密证书内容。
  enc_private_key
    string    加密私钥内容。
  enc_sm2_enveloped_key
    string    加密私钥的国密GMT0009标准规范SM2数字信封。
  signed_and_enveloped_data
    string    加密私钥的国密GMT0010标准规范签名数字信封。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "certificate": "-----BEGIN CERTIFICATE-----\r\n******\r\n-----END CERTIFICATE-----",
  "certificate_chain": "-----BEGIN CERTIFICATE-----\r\n******\r\n-----END CERTIFICATE-----\r\n-----BEGIN CERTIFICATE-----\r\n******\r\n-----END CERTIFICATE-----",
  "private_key": "-----BEGIN RSA PRIVATE KEY-----\r\n******\r\n-----END RSA PRIVATE KEY-----\r\n"
}
```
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
