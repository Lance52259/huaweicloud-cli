# SetCertForDomain

上传/修改域名对应证书

- 云服务：AAD（AAD）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/aad/external/domains/certificate`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cert_name
    required    string    body    证书名称
  --domain_id
    required    string    body    域名id
  --op_type
    required    integer    body    操作类型。0 - 上传， 1 - 更换
  --cert_file
    optional    string    body    证书文件。上传新证书(op_type为0)时必填，更换为已有证书(op_type为1)时置空
  --cert_key_file
    optional    string    body    私钥文件。上传新证书(op_type为0)时必填，更换为已有证书(op_type为1)时置空
```

## 请求示例

1. 执行 `hcloud AAD SetCertForDomain/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AAD SetCertForDomain/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cert_file": "value",
    "cert_key_file": "value",
    "cert_name": "value",
    "domain_id": "value",
    "op_type": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud AAD SetCertForDomain/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
