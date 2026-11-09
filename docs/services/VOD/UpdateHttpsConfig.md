# UpdateHttpsConfig

点播提供给域名配置https证书的接口。

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`PUT /v1.0/{{project_id}}/asset/domain/https`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --domain
    required    string    body    加速域名
  --cert_id
    optional    string    body    scm证书ID，若来源是scm则必填
  --cert_name
    optional    string    body    证书名称，若来源是scm则非必填，不填默认取scm上的证书名称
  --certificate
    optional    string    body    证书内容，若来源是user则需填写，来源是scm则非必填
  --force_redirect_https
    optional    integer    body    客户端请求是否强制重定向，0表示不重定向，1表示重定向，默认0
  --http2
    optional    integer    body    是否使用HTTP2.0，0表示不使用HTTP2.0，1表示使用，默认0
  --https_status
    optional    integer    body    https配置，0为关闭https配置，1为开启https配置，默认0
  --private_key
    optional    string    body    私钥，若来源是user则需填写，来源是scm则非必填
  --source
    optional    string    body    来源，user表示用户自己上传，scm表示scm证书，默认user
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud VOD UpdateHttpsConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD UpdateHttpsConfig --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cert_id": "string",
    "cert_name": "string",
    "certificate": "string",
    "domain": "string",
    "force_redirect_https": 0,
    "http2": 0,
    "https_status": 0,
    "private_key": "string",
    "source": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud VOD UpdateHttpsConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
