# ImportBackup

同步线下混合云VMware备份副本

- 云服务：CBR（CBR）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/backups/sync`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --sync.[N].backup_id
    required    string    body    备份副本ID
  --sync.[N].backup_name
    required    string    body    备份名称
  --sync.[N].bucket_name
    required    string    body    桶名
  --sync.[N].created_at
    required    integer    body    备份时间戳，例如1548898428
  --sync.[N].image_path
    required    string    body    备份链在存储单元上的路径
  --sync.[N].resource_id
    required    string    body    备份对象ID
  --sync.[N].resource_name
    required    string    body    备份对象名称
  --sync.[N].resource_type
    required    string    body    备份对象资源类型
```

## 请求示例

1. 执行 `hcloud CBR ImportBackup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBR ImportBackup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "sync": [
      {
        "backup_id": "value",
        "backup_name": "value",
        "bucket_name": "value",
        "created_at": 1,
        "image_path": "value",
        "resource_id": "value",
        "resource_name": "value",
        "resource_type": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CBR ImportBackup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  sync.[N].backup_id
    string    备份副本ID
  sync.[N].operation_log_id
    string    同步任务ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "sync": [
    {
      "backup_id": "1f9e6b47-7655-4a19-b563-21b4ef023025",
      "operation_log_id": "154f0a9d-ba53-4e91-a3e2-a918710a9e0d"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
