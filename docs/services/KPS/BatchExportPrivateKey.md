# BatchExportPrivateKey

批量导出密钥对私钥，单次最多导出10条数据

- 云服务：KPS（KPS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/keypairs/private-key/batch-export`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --[N].keypair.fingerprint
    optional    string    body    SSH密钥对应指纹信息
  --[N].keypair.frozen_state
    optional    string    body    冻结状态
    - 0：正常状态
    - 1：普通冻结
    - 2：公安冻结
    - 3：普通冻结及公安冻结
    - 4：违规冻结
    - 5：普通冻结及违规冻结
    - 6：公安冻结及违规冻结
    - 7：普通冻结、公安冻结及违规冻结
    - 8：未实名认证冻结
    - 9：普通冻结及未实名认证冻结
    - 10：公安冻结及未实名认证冻结
  --[N].keypair.is_key_protection
    optional    boolean    body    是否托管密钥
  --[N].keypair.name
    optional    string    body    SSH密钥对的名称
  --[N].keypair.public_key
    optional    string    body    SSH密钥对对应的publicKey信息
  --[N].keypair.scope
    optional    string    body    租户级或者用户级。domain或user。
  --[N].keypair.type
    optional    string    body    SSH密钥对的类型，值为“ssh”或“x509”
```

## 请求示例

1. 执行 `hcloud KPS BatchExportPrivateKey --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KPS BatchExportPrivateKey --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "keypair": {
      "fingerprint": "value",
      "frozen_state": "value",
      "is_key_protection": true,
      "name": "value",
      "public_key": "value",
      "scope": "value",
      "type": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud KPS BatchExportPrivateKey --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"keypairs.zip"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
