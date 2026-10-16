# AuthorizeBackupDownload

授权租户使用OBS Browser+方式下载备份文件，支持实例级、表级的全量备份及差量备份。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/backups/{{backup_id}}/download/authorization`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    用户Token。
    通过调用IAM服务[获取用户token](https://support.huaweicloud.com/intl/zh-cn/api-iam/iam_30_0001.html)。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --backup_id
    required    string    path    **参数解释**:
    备份ID。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
```

## 请求示例

```bash
hcloud GaussDBforopenGauss AuthorizeBackupDownload --cli-profile=profileName --project_id=value --backup_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  bucket
    string    **参数解释**:
    文件所在桶名。
    **取值范围**:
    不涉及。
  file_paths.[N]
    array<string>    **参数解释**:
    通过OBS Browser+下载备份文件的路径名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bucket": "dbsbucket.cn.xianhz.1.078ed4a64e00d4ae0fabc00f65551980",
  "file_paths": [
    "078ed4ac3c00d4ac1fd0c00fe39354bf_948249a358984ebe83cb6b2f380ad190in14/Snapshot/1703233711888"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
