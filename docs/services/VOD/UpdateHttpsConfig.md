# UpdateHttpsConfig

点播提供给域名配置https证书的接口。

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`PUT /v1.0/{{project_id}}/asset/domain/https`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud VOD UpdateHttpsConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD UpdateHttpsConfig --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cert_id": "value",
    "cert_name": "value",
    "certificate": "value",
    "domain": "value",
    "force_redirect_https": 1,
    "http2": 1,
    "https_status": 1,
    "private_key": "value",
    "source": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud VOD UpdateHttpsConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
