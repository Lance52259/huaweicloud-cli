# UpdateAccessAddressBackupConfig

该接口用于修改云办公服务接入地址备份配置。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/access-config/address-backup`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --access_config.[N].backup_info.[N].address
    optional    string    body    接入备份地址。
  --access_config.[N].backup_info.[N].address_custom
    optional    string    body    租户自定义接入备份地址。
  --access_config.[N].backup_info.[N].priority
    optional    integer    body    优先级，数字越小，优先级越高，取值1-255。
  --access_config.[N].backup_mode
    optional    string    body    备份模式是否开启。
    - ON:开启。
    - OFF:关闭。
  --access_config.[N].site_id
    optional    string    body    站点Id。
```

## 请求示例

1. 执行 `hcloud Workspace UpdateAccessAddressBackupConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace UpdateAccessAddressBackupConfig --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "access_config": [
      {
        "backup_info": [
          {
            "address": "value",
            "address_custom": "value",
            "priority": 1
          }
        ],
        "backup_mode": "value",
        "site_id": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace UpdateAccessAddressBackupConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
