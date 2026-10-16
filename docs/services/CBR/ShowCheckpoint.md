# ShowCheckpoint

根据还原点ID查询指定还原点

- 云服务：CBR（CBR）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/checkpoints/{{checkpoint_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --checkpoint_id
    required    string    path    还原点ID
```

## 请求示例

```bash
hcloud CBR ShowCheckpoint --cli-profile=profileName --project_id=value --checkpoint_id=value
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
    "created_at": "2019-05-10T07:59:12.036982",
    "extra_info": null,
    "id": "8b0851a8-adf3-4f4c-a914-dead08bf9664",
    "project_id": "4229d7a45436489f8c3dc2b1d35d4987",
    "status": "available",
    "vault": {
      "id": "3b5816b5-f29c-4172-9d9a-76c719a659ce",
      "name": "vault-be94",
      "provider_id": "0daac4c5-6707-4851-97ba-169e36266b66",
      "resources": [
        {
          "extra_info": null,
          "id": "94eba8b2-acc9-4d82-badc-127144cc5526",
          "name": "ecs-1f0f-0002",
          "protect_status": "available",
          "resource_size": "40",
          "type": "OS::Nova::Server"
        }
      ]
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
