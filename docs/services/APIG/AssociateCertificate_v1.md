# AssociateCertificate

如果创建API时，“定义API请求”使用HTTPS请求协议，那么在独立域名中需要添加SSL证书。
本章节主要介绍为特定域名绑定证书。

- 云服务：APIG（APIG）
- 接口版本：v1
- 请求方式：`POST /v1.0/apigw/api-groups/{{group_id}}/domains/{{domain_id}}/certificate`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    域名的编号
  --group_id
    required    string    path    分组的编号
  --cert_content
    required    string    body    证书内容
  --name
    required    string    body    证书名称。长度为4 ~ 50位的字符串，字符串由中文、英文字母、数字、下划线组成，且只能以英文或中文开头。
  --private_key
    required    string    body    私钥内容
```

## 请求示例

1. 执行 `hcloud APIG AssociateCertificate/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG AssociateCertificate/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cert_content": "value",
    "name": "value",
    "private_key": "value"
  },
  "path": {
    "domain_id": "value",
    "group_id": "value"
  }
}
```

```bash
hcloud APIG AssociateCertificate/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  ssl_name
    string    证书的名称
  url_domain
    string    自定义域名
  ssl_id
    string    证书的编号
  id
    string    自定义域名的编号
  status
    integer    解析状态值
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "id": " b9be707660c5406394f8973e087bae20",
  "ssl_id": "0a515af69f4e4dcca84fbf85f68c0e27",
  "ssl_name": "test_ssl",
  "status": 3,
  "url_domain": "www.example.com"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
