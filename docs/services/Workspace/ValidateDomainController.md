# ValidateDomainController

校验域控有效性。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/domain-controllers/validation`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --dc_ip
    required    string    body    域控制器IP地址。
  --dc_name
    required    string    body    域控制器名称。
  --domain
    required    string    body    域名。
  --domain_admin_account
    optional    string    body    域管理员账号。
  --domain_password
    optional    string    body    域管理员账号密码。
  --is_ldaps_enable
    optional    boolean    body    是否开启LDAPS。
  --ldaps_certificate
    optional    string    body    LDAPS用的密钥证书。
```

## 请求示例

1. 执行 `hcloud Workspace ValidateDomainController --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ValidateDomainController --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "dc_ip": "value",
    "dc_name": "value",
    "domain": "value",
    "domain_admin_account": "value",
    "domain_password": "value",
    "is_ldaps_enable": true,
    "ldaps_certificate": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace ValidateDomainController --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
