# ModifyBackupEncryptStatus

打开或关闭备份加密。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/backups/encryption`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --instance_id
    required    string    path    租户在某一project下的实例ID。
  --encryption_status
    required    string    body    开启或关闭加密。不区分大小写。
  --kms_key_id
    optional    string    body    kms加密ID。加密时必传，关闭加密时候不传。
  --type
    optional    string    body    加密类型。当前只支持kms。
    开启加密时必传，关闭加密时不传。
    不区分大小写。
```

## 请求示例

1. 执行 `hcloud GaussDB ModifyBackupEncryptStatus --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ModifyBackupEncryptStatus --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "encryption_status": "value",
    "kms_key_id": "value",
    "type": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB ModifyBackupEncryptStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  encryption_status
    string    备份加密状态。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "encryption_status": "on"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
