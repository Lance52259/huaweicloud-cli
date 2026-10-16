# CreateDomain

创建防护域名

- 云服务：AAD（AAD）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/aad/external/domains`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud AAD CreateDomain/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AAD CreateDomain/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "domain_name": "value",
    "enterprise_project_id": "value",
    "port_http": [
      {}
    ],
    "port_https": [
      {}
    ],
    "real_server": "value",
    "real_server_type": 1,
    "vips": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud AAD CreateDomain/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
