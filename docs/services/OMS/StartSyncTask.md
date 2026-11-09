# StartSyncTask

同步任务停止后，调用该接口以启动同步任务(目前只支持华北-北京四、华东-上海一和西南-贵阳一地区)。

- 云服务：OMS（OMS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/sync-tasks/{{sync_task_id}}/start`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud OMS StartSyncTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OMS StartSyncTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "dst_ak": "dst_ak",
    "dst_crypto_type": "DEFAULT",
    "dst_kms_key_id": "0d0466b0-e727-4d9c-b35d-f84bb474a37f",
    "dst_sk": "dst_sk",
    "source_cdn_authentication_key": "source_cdn_authentication_key",
    "source_cdn_crypto_type": "DEFAULT",
    "source_cdn_kms_key_id": "0d0466b0-e727-4d9c-b35d-f84bb474a37f",
    "src_ak": "src_ak",
    "src_crypto_type": "DEFAULT",
    "src_kms_key_id": "0d0466b0-e727-4d9c-b35d-f84bb474a37f",
    "src_sk": "src_sk"
  },
  "path": {
    "project_id": "value",
    "sync_task_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud OMS StartSyncTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
