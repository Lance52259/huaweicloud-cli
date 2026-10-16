# ListAccessAddressBackupConfig

该接口用于获取云办公服务接入地址备份配置。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/access-config/address-backup`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud Workspace ListAccessAddressBackupConfig --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  access_config.[N].site_id
    string    站点Id。
  access_config.[N].backup_mode
    string    备份模式是否开启。
    - ON:开启。
    - OFF:关闭。
  access_config.[N].backup_info.[N].priority
    integer    优先级，数字越小，优先级越高，取值1-255。
  access_config.[N].backup_info.[N].address
    string    接入备份地址。
  access_config.[N].backup_info.[N].address_custom
    string    租户自定义接入备份地址。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "access_config": [
    {
      "backup_info": [
        {
          "address": "string",
          "address_custom": "string",
          "priority": 255
        }
      ],
      "backup_mode": "string",
      "site_id": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
