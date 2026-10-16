# CreateCert

创建证书。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/certmanager/private-certificate-authorities`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --crl_configuration.enable
    required    boolean    body    是否开启crl配置。
  --crl_configuration.type
    required    string    body    系统生成SYSTEM, 用户自定义CUSTOMIZE。
  --crl_configuration.valid_day
    required    integer    body    更新周期。
  --distinguished_name.common_name
    required    string    body    ca名称。
  --distinguished_name.country
    required    string    body    国家/地区。
  --distinguished_name.locality
    required    string    body    城市。
  --distinguished_name.organization
    required    string    body    公司名称。
  --distinguished_name.organizational_unit
    required    string    body    部门名称。
  --distinguished_name.state
    required    string    body    省份/州。
  --key_algorithm
    required    string    body    密钥对生成算法 RSA-2048 RSA-3072。
  --signature_algorithm
    required    string    body    签名哈希算法 SHA-256 SHA-512。
  --validity.type
    required    string    body    时间单位, YEAR 年。
  --validity.value
    required    integer    body    时间数值。
  --crl_configuration.crl_url
    optional    string    body    当用户自定义时手动输入。
  --validity.start_from
    optional    string    body    证书过期时间。
```

## 请求示例

1. 执行 `hcloud Workspace CreateCert --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace CreateCert --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "crl_configuration": {
      "crl_url": "value",
      "enable": true,
      "type": "value",
      "valid_day": 1
    },
    "distinguished_name": {
      "common_name": "value",
      "country": "value",
      "locality": "value",
      "organization": "value",
      "organizational_unit": "value",
      "state": "value"
    },
    "key_algorithm": "value",
    "signature_algorithm": "value",
    "validity": {
      "start_from": "value",
      "type": "value",
      "value": 1
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace CreateCert --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
