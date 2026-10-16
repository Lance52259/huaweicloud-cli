# CinderListQuotasV3

查询租户的详细配额。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`GET /v3/{{project_id}}/os-quota-sets/{{target_project_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --target_project_id
    required    string    path    目标的项目ID。与project_id保持一致即可。
  --usage
    required    string    query    是否查询配额详细信息。当前只支持传true。
```

## 请求示例

```bash
hcloud EVS CinderListQuotasV3 --cli-profile=profileName --project_id=value --target_project_id=value --usage=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quota_set.backup_gigabytes.in_use
    integer    已使用的数量。
  quota_set.backup_gigabytes.limit
    integer    最大的数量。
  quota_set.backup_gigabytes.reserved
    integer    预留属性。
  quota_set.backups.in_use
    integer    已使用的数量。
  quota_set.backups.limit
    integer    最大的数量。
  quota_set.backups.reserved
    integer    预留属性。
  quota_set.gigabytes.in_use
    integer    已使用的数量。
  quota_set.gigabytes.limit
    integer    最大的数量。
  quota_set.gigabytes.reserved
    integer    预留属性。
  quota_set.id
    string    项目ID。
  quota_set.snapshots.in_use
    integer    已使用的数量。
  quota_set.snapshots.limit
    integer    最大的数量。
  quota_set.snapshots.reserved
    integer    预留属性。
  quota_set.volumes.in_use
    integer    已使用的数量。
  quota_set.volumes.limit
    integer    最大的数量。
  quota_set.volumes.reserved
    integer    预留属性。
  quota_set.gigabytes_SATA.in_use
    integer    已使用的数量。
  quota_set.gigabytes_SATA.limit
    integer    最大的数量。
  quota_set.gigabytes_SATA.reserved
    integer    预留属性。
  quota_set.snapshots_SATA.in_use
    integer    已使用的数量。
  quota_set.snapshots_SATA.limit
    integer    最大的数量。
  quota_set.snapshots_SATA.reserved
    integer    预留属性。
  quota_set.volumes_SATA.in_use
    integer    已使用的数量。
  quota_set.volumes_SATA.limit
    integer    最大的数量。
  quota_set.volumes_SATA.reserved
    integer    预留属性。
  quota_set.gigabytes_SAS.in_use
    integer    已使用的数量。
  quota_set.gigabytes_SAS.limit
    integer    最大的数量。
  quota_set.gigabytes_SAS.reserved
    integer    预留属性。
  quota_set.snapshots_SAS.in_use
    integer    已使用的数量。
  quota_set.snapshots_SAS.limit
    integer    最大的数量。
  quota_set.snapshots_SAS.reserved
    integer    预留属性。
  quota_set.volumes_SAS.in_use
    integer    已使用的数量。
  quota_set.volumes_SAS.limit
    integer    最大的数量。
  quota_set.volumes_SAS.reserved
    integer    预留属性。
  quota_set.gigabytes_SSD.in_use
    integer    已使用的数量。
  quota_set.gigabytes_SSD.limit
    integer    最大的数量。
  quota_set.gigabytes_SSD.reserved
    integer    预留属性。
  quota_set.snapshots_SSD.in_use
    integer    已使用的数量。
  quota_set.snapshots_SSD.limit
    integer    最大的数量。
  quota_set.snapshots_SSD.reserved
    integer    预留属性。
  quota_set.volumes_SSD.in_use
    integer    已使用的数量。
  quota_set.volumes_SSD.limit
    integer    最大的数量。
  quota_set.volumes_SSD.reserved
    integer    预留属性。
  quota_set.gigabytes_ESSD.in_use
    integer    已使用的数量。
  quota_set.gigabytes_ESSD.limit
    integer    最大的数量。
  quota_set.gigabytes_ESSD.reserved
    integer    预留属性。
  quota_set.snapshots_ESSD.in_use
    integer    已使用的数量。
  quota_set.snapshots_ESSD.limit
    integer    最大的数量。
  quota_set.snapshots_ESSD.reserved
    integer    预留属性。
  quota_set.volumes_ESSD.in_use
    integer    已使用的数量。
  quota_set.volumes_ESSD.limit
    integer    最大的数量。
  quota_set.volumes_ESSD.reserved
    integer    预留属性。
  quota_set.gigabytes_GPSSD.in_use
    integer    已使用的数量。
  quota_set.gigabytes_GPSSD.limit
    integer    最大的数量。
  quota_set.gigabytes_GPSSD.reserved
    integer    预留属性。
  quota_set.snapshots_GPSSD.in_use
    integer    已使用的数量。
  quota_set.snapshots_GPSSD.limit
    integer    最大的数量。
  quota_set.snapshots_GPSSD.reserved
    integer    预留属性。
  quota_set.volumes_GPSSD.in_use
    integer    已使用的数量。
  quota_set.volumes_GPSSD.limit
    integer    最大的数量。
  quota_set.volumes_GPSSD.reserved
    integer    预留属性。
  quota_set.per_volume_gigabytes.in_use
    integer    已使用的数量。
  quota_set.per_volume_gigabytes.limit
    integer    最大的数量。
  quota_set.per_volume_gigabytes.reserved
    integer    预留属性。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quota_set": {
    "backup_gigabytes": {
      "in_use": 51,
      "limit": 5120,
      "reserved": 0
    },
    "backups": {
      "in_use": 10,
      "limit": 100,
      "reserved": 0
    },
    "gigabytes": {
      "in_use": 2792,
      "limit": 42790,
      "reserved": 0
    },
    "gigabytes_SAS": {
      "in_use": 21,
      "limit": -1,
      "reserved": 0
    },
    "gigabytes_SATA": {
      "in_use": 168,
      "limit": -1,
      "reserved": 0
    },
    "gigabytes_SSD": {
      "in_use": 1085,
      "limit": -1,
      "reserved": 0
    },
    "id": "cd631140887d4b6e9c786b67a6dd4c02",
    "snapshots": {
      "in_use": 6,
      "limit": 10,
      "reserved": 0
    },
    "snapshots_SAS": {
      "in_use": 0,
      "limit": -1,
      "reserved": 0
    },
    "snapshots_SATA": {
      "in_use": 0,
      "limit": -1,
      "reserved": 0
    },
    "snapshots_SSD": {
      "in_use": 0,
      "limit": -1,
      "reserved": 0
    },
    "volumes": {
      "in_use": 108,
      "limit": -1,
      "reserved": 0
    },
    "volumes_SAS": {
      "in_use": 2,
      "limit": -1,
      "reserved": 0
    },
    "volumes_SATA": {
      "in_use": 8,
      "limit": -1,
      "reserved": 0
    },
    "volumes_SSD": {
      "in_use": 28,
      "limit": -1,
      "reserved": 0
    }
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error": {
    "code": "XXX",
    "message": "XXXX"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
