# CreateDomain

创建防护域名

- 云服务：AAD（AAD）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/aad/external/domains`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --domain_name
    required    string    body    域名
  --enterprise_project_id
    required    string    body    企业项目id，与接入的高防实例所属企业项目保持一致。可在华为云EPS服务中查看企业项目id，default企业项目id为"0"。
  --real_server
    required    string    body    源站ip/源站域名
  --real_server_type
    required    integer    body    源站类型。 0 - 源站IP， 1 - 源站域名。
  --vips.[N]
    required    array<string>    body    高防实例ip列表。多个高防实例ip必须属于同一企业项目。
  --port_http.[N]
    optional    array<integer>    body    HTTP端口，与port_https不能同时为空。DDoS高防支持的HTTP端口可在控制台查看。
  --port_https.[N]
    optional    array<integer>    body    HTTPS端口，与port_http不能同时为空。DDoS高防支持的HTTPS端口可在控制台查看。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AAD CreateDomain/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AAD CreateDomain/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "domain_name": "example.com",
    "enterprise_project_id": 0,
    "port_http": [
      {}
    ],
    "port_https": [
      {}
    ],
    "real_server": "1.1.1.1",
    "real_server_type": 0,
    "vips": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AAD CreateDomain/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  cname
    string    高防提供的CNAME地址
  domainId
    string    域名id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cname": "29xxxxxxxxxxxx1e.huaweisafedns.cn",
  "domainId": "81c8xxxxxxxxxxxxxxxx11c9"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
