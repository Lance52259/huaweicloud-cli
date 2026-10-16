# CreateCheckpoint

对存储库执行备份，生成备份还原点

- 云服务：CBR（CBR）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/checkpoints`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --checkpoint.vault_id
    required    string    body    存储库ID
  --checkpoint.parameters.auto_trigger
    optional    boolean    body    是否自动触发,true：自动触发，false：非自动触发。
  --checkpoint.parameters.description
    optional    string    body    备份描述
  --checkpoint.parameters.incremental
    optional    boolean    body    是否增量备份，true：增量备份，false：非增量备份。
  --checkpoint.parameters.name
    optional    string    body    备份名称
  --checkpoint.parameters.policy_id
    optional    string    body    自动备份时的策略id
  --checkpoint.parameters.resource_details.[N].extra_info.exclude_volumes.[N]
    optional    array<string>    body    需要排除备份的卷id。仅在多系统盘备份特性中有效，排除不需要备份的磁盘。当虚拟机新绑定磁盘时，也能继续排除之前设置不用备份的卷。
  --checkpoint.parameters.resource_details.[N].extra_info.include_volumes.[N].id
    optional    string    body    卷ID，仅支持uuid
  --checkpoint.parameters.resource_details.[N].extra_info.include_volumes.[N].os_version
    optional    string    body    操作系统类型
  --checkpoint.parameters.resource_details.[N].id
    optional    string    body    待备份资源id
  --checkpoint.parameters.resource_details.[N].name
    optional    string    body    待备份资源名称，长度限制：0-255
  --checkpoint.parameters.resource_details.[N].type
    optional    string    body    待备份资源的类型, 云服务器: OS::Nova::Server, 云硬盘: OS::Cinder::Volume, 裸金属服务器: OS::Ironic::BareMetalServer, 线下本地服务器: OS::Native::Server, 弹性文件系统: OS::Sfs::Turbo, 云桌面：OS::Workspace::DesktopV2
  --checkpoint.parameters.resources.[N]
    optional    array<string>    body    待备份的资源id列表:uuid
  --checkpoint.parameters.retention_duration_days
    optional    integer    body    **参数解释**：
    手动备份的保留时长，单位为天。设置该参数后，备份副本将在保留时长到期后自动删除。用于为手动备份设置自动过期时间，避免手动备份堆积导致存储容量浪费。不设置此参数时，备份将永久保留。
    **约束限制**：
    当auto_trigger为true时不支持传此参数，自动备份的保留时间由关联的备份策略指定。auto_trigger不传或为false时支持指定此参数。
    **取值范围**：
    -  1~36500：指定保留天数，备份将在创建时间 + 该天数后到期并自动删除。
    - -1：永久保留，备份不会自动过期。
    
    **默认取值**：
    -1
    > 该特性目前处于公测阶段，部分Region可能无法使用
```

## 请求示例

1. 执行 `hcloud CBR CreateCheckpoint --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBR CreateCheckpoint --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "checkpoint": {
      "parameters": {
        "auto_trigger": true,
        "description": "value",
        "incremental": true,
        "name": "value",
        "policy_id": "value",
        "resource_details": [
          {
            "extra_info": {
              "exclude_volumes": [
                {}
              ],
              "include_volumes": [
                {
                  "id": "value",
                  "os_version": "value"
                }
              ]
            },
            "id": "value",
            "name": "value",
            "type": "value"
          }
        ],
        "resources": [
          {}
        ],
        "retention_duration_days": 1
      },
      "vault_id": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CBR CreateCheckpoint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  checkpoint.created_at
    string    创建时间，例如:"2020-02-05T10:38:34.209782"
  checkpoint.id
    string    还原点ID
  checkpoint.project_id
    string    项目ID
  checkpoint.status
    string    状态:available,deleting,protecting,deleted,error-deleting,error
  checkpoint.vault.id
    string    存储库id
  checkpoint.vault.name
    string    存储库名称
  checkpoint.vault.resources.[N].extra_info
    string    资源附加信息
  checkpoint.vault.resources.[N].id
    string    待备份资源id
  checkpoint.vault.resources.[N].name
    string    待备份资源名称
  checkpoint.vault.resources.[N].protect_status
    string    保护状态。available（可用），error（错误），protecting（备份中），restoring（恢复中），removing（删除中）。
  checkpoint.vault.resources.[N].resource_size
    string    资源已分配容量,单位为GB
  checkpoint.vault.resources.[N].type
    string    待备份资源的类型: OS::Nova::Server, OS::Cinder::Volume, OS::Ironic::BareMetalServer, OS::Native::Server, OS::Sfs::Turbo, OS::Workspace::DesktopV2
  checkpoint.vault.resources.[N].backup_size
    string    副本大小
  checkpoint.vault.resources.[N].backup_count
    string    副本数量
  checkpoint.vault.skipped_resources.[N].id
    string    资源ID
  checkpoint.vault.skipped_resources.[N].type
    string    资源类型
  checkpoint.vault.skipped_resources.[N].name
    string    资源名称
  checkpoint.vault.skipped_resources.[N].code
    string    请参见[错误码](ErrorCode.xml)。
  checkpoint.vault.skipped_resources.[N].reason
    string    跳过原因，例如：该资源正在备份中。
  checkpoint.extra_info.name
    string    备份名称
  checkpoint.extra_info.description
    string    备份描述
  checkpoint.extra_info.retention_duration
    integer    备份保留天数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "checkpoint": {
    "created_at": "2019-05-10T07:59:12.733403",
    "extra_info": {
      "description": "backup_description",
      "name": "backup_name",
      "retention_duration": -1
    },
    "id": "8b0851a8-adf3-4f4c-a914-dead08bf9664",
    "project_id": "4229d7a45436489f8c3dc2b1d35d4987",
    "status": "protecting",
    "vault": {
      "id": "3b5816b5-f29c-4172-9d9a-76c719a659ce",
      "name": "vault-be94",
      "resources": [
        {
          "extra_info": null,
          "id": "94eba8b2-acc9-4d82-badc-127144cc5526",
          "name": "ecs-1f0f-0002",
          "protect_status": "available",
          "resource_size": "40",
          "type": "OS::Nova::Server"
        }
      ],
      "skipped_resources": []
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
