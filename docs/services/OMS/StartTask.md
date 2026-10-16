# StartTask

迁移任务暂停或失败后，调用该接口以启动任务。

- 云服务：OMS（OMS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/tasks/{{task_id}}/start`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    integer    path    迁移任务ID。
  --dst_ak
    required    string    body    目的端节点AK（最大长度100个字符）。
  --dst_sk
    required    string    body    目的端节点SK（最大长度100个字符）。
  --connection_string
    optional    string    body    连接字符串，用于微软云Blob鉴权
  --dst_crypto_type
    optional    string    body    加解密类型，默认为DEFAULT，可选类型为DEFAULT、KMS
  --dst_kms_key_id
    optional    string    body    KMS密钥ID，36个字符
  --dst_security_token
    optional    string    body    目标端节点临时Token
  --json_auth_file
    optional    string    body    用于谷歌云Cloud Storage鉴权
  --migrate_failed_object
    optional    boolean    body    迁移类型，标识是否为全量迁移，默认false（全量迁移）。
    值为true时表示只重传失败对象。
    值为空或者为false时表示全量迁移。
  --source_cdn_authentication_key
    optional    string    body    CDN鉴权密钥。
  --source_cdn_crypto_type
    optional    string    body    加解密类型，默认为DEFAULT，可选类型为DEFAULT、KMS
  --source_cdn_kms_key_id
    optional    string    body    KMS密钥ID，36个字符
  --src_ak
    optional    string    body    源端节点AK（最大长度100个字符）。URL列表迁移任务不需要填写此参数。
  --src_crypto_type
    optional    string    body    加解密类型，默认为DEFAULT，可选类型为DEFAULT、KMS
  --src_kms_key_id
    optional    string    body    KMS密钥ID，36个字符
  --src_security_token
    optional    string    body    源端节点临时Token
  --src_sk
    optional    string    body    源端节点SK（最大长度100个字符）。URL列表迁移任务不需要填写此参数。
```

## 请求示例

1. 执行 `hcloud OMS StartTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OMS StartTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "connection_string": "value",
    "dst_ak": "value",
    "dst_crypto_type": "value",
    "dst_kms_key_id": "value",
    "dst_security_token": "value",
    "dst_sk": "value",
    "json_auth_file": "value",
    "migrate_failed_object": true,
    "source_cdn_authentication_key": "value",
    "source_cdn_crypto_type": "value",
    "source_cdn_kms_key_id": "value",
    "src_ak": "value",
    "src_crypto_type": "value",
    "src_kms_key_id": "value",
    "src_security_token": "value",
    "src_sk": "value"
  },
  "path": {
    "project_id": "value",
    "task_id": 1
  }
}
```

```bash
hcloud OMS StartTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
