# StartSyncTask

同步任务停止后，调用该接口以启动同步任务(目前只支持华北-北京四、华东-上海一和西南-贵阳一地区)。

- 云服务：OMS（OMS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/sync-tasks/{{sync_task_id}}/start`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --sync_task_id
    required    string    path    同步任务ID。
  --dst_ak
    required    string    body    目的端节点AK（最大长度100个字符）。
  --dst_sk
    required    string    body    目的端节点SK（最大长度100个字符）。
  --src_ak
    required    string    body    源端节点AK（最大长度100个字符）。URL列表迁移任务不需要填写此参数。
  --src_sk
    required    string    body    源端节点SK（最大长度100个字符）。URL列表迁移任务不需要填写此参数。
  --dst_crypto_type
    optional    string    body    加解密类型，默认为DEFAULT，可选类型为DEFAULT、KMS
  --dst_kms_key_id
    optional    string    body    KMS密钥ID，36个字符
  --source_cdn_authentication_key
    optional    string    body    CDN鉴权密钥。
  --source_cdn_crypto_type
    optional    string    body    加解密类型，默认为DEFAULT，可选类型为DEFAULT、KMS
  --source_cdn_kms_key_id
    optional    string    body    KMS密钥ID，36个字符
  --src_crypto_type
    optional    string    body    加解密类型，默认为DEFAULT，可选类型为DEFAULT、KMS
  --src_kms_key_id
    optional    string    body    KMS密钥ID，36个字符
```

## 请求示例

1. 执行 `hcloud OMS StartSyncTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OMS StartSyncTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "dst_ak": "value",
    "dst_crypto_type": "value",
    "dst_kms_key_id": "value",
    "dst_sk": "value",
    "source_cdn_authentication_key": "value",
    "source_cdn_crypto_type": "value",
    "source_cdn_kms_key_id": "value",
    "src_ak": "value",
    "src_crypto_type": "value",
    "src_kms_key_id": "value",
    "src_sk": "value"
  },
  "path": {
    "project_id": "value",
    "sync_task_id": "value"
  }
}
```

```bash
hcloud OMS StartSyncTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
