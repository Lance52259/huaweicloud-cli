# CinderListExtensionsV3

查询扩展接口。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`GET /v3/{{project_id}}/extensions`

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
hcloud EVS CinderListExtensionsV3 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  extensions.[N].alias
    string    扩展的别名。
  extensions.[N].description
    string    描述
  extensions.[N].links.[N].href
    string    对应的快捷链接。
  extensions.[N].links.[N].rel
    string    快捷链接标记名称。
  extensions.[N].name
    string    云硬盘传递的名称。
  extensions.[N].updated
    string    最后的更新时间。
    
    时间格式：UTC YYYY-MM-DDTHH:MM:SS.+XX.XX，其中+XX.XX表示时区。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "extensions": [
    {
      "alias": "OS-SCH-HNT",
      "description": "Pass arbitrary key/value pairs to the scheduler.",
      "links": [],
      "name": "SchedulerHints",
      "updated": "2013-04-18T00:00:00+00:00"
    },
    {
      "alias": "os-hosts",
      "description": "Admin-only host administration.",
      "links": [],
      "name": "Hosts",
      "updated": "2011-06-29T00:00:00+00:00"
    },
    {
      "alias": "os-vol-tenant-attr",
      "description": "Expose the internal project_id as an attribute of a volume.",
      "links": [],
      "name": "VolumeTenantAttribute",
      "updated": "2011-11-03T00:00:00+00:00"
    },
    {
      "alias": "os-quota-sets",
      "description": "Quota management support.",
      "links": [],
      "name": "Quotas",
      "updated": "2011-08-08T00:00:00+00:00"
    },
    {
      "alias": "os-types-manage",
      "description": "Types manage support.",
      "links": [],
      "name": "TypesManage",
      "updated": "2011-08-24T00:00:00+00:00"
    },
    {
      "alias": "os-volume-encryption-metadata",
      "description": "Volume encryption metadata retrieval support.",
      "links": [],
      "name": "VolumeEncryptionMetadata",
      "updated": "2013-07-10T00:00:00+00:00"
    },
    {
      "alias": "backups",
      "description": "Backups support.",
      "links": [],
      "name": "Backups",
      "updated": "2012-12-12T00:00:00+00:00"
    },
    {
      "alias": "os-snapshot-actions",
      "description": "Enable snapshot manager actions.",
      "links": [],
      "name": "SnapshotActions",
      "updated": "2013-07-16T00:00:00+00:00"
    },
    {
      "alias": "os-volume-actions",
      "description": "Enable volume actions",
      "links": [],
      "name": "VolumeActions",
      "updated": "2012-05-31T00:00:00+00:00"
    },
    {
      "alias": "os-used-limits",
      "description": "Provide data on limited resources that are being used.",
      "links": [],
      "name": "UsedLimits",
      "updated": "2013-10-03T00:00:00+00:00"
    },
    {
      "alias": "os-volume-unmanage",
      "description": "Enable volume unmanage operation.",
      "links": [],
      "name": "VolumeUnmanage",
      "updated": "2012-05-31T00:00:00+00:00"
    },
    {
      "alias": "os-vol-host-attr",
      "description": "Expose host as an attribute of a volume.",
      "links": [],
      "name": "VolumeHostAttribute",
      "updated": "2011-11-03T00:00:00+00:00"
    },
    {
      "alias": "encryption",
      "description": "Encryption support for volume types.",
      "links": [],
      "name": "VolumeTypeEncryption",
      "updated": "2013-07-01T00:00:00+00:00"
    },
    {
      "alias": "os-availability-zone",
      "description": "Describe Availability Zones.",
      "links": [],
      "name": "AvailabilityZones",
      "updated": "2013-06-27T00:00:00+00:00"
    },
    {
      "alias": "qos-specs",
      "description": "QoS specs support.",
      "links": [],
      "name": "Qos_specs_manage",
      "updated": "2013-08-02T00:00:00+00:00"
    },
    {
      "alias": "os-types-extra-specs",
      "description": "Type extra specs support.",
      "links": [],
      "name": "TypesExtraSpecs",
      "updated": "2011-08-24T00:00:00+00:00"
    },
    {
      "alias": "os-vol-mig-status-attr",
      "description": "Expose migration_status as an attribute of a volume.",
      "links": [],
      "name": "VolumeMigStatusAttribute",
      "updated": "2013-08-08T00:00:00+00:00"
    },
    {
      "alias": "os-image-create",
      "description": "Allow creating a volume from an image in the Create Volume v1 API.",
      "links": [],
      "name": "CreateVolumeExtension",
      "updated": "2012-08-13T00:00:00+00:00"
    },
    {
      "alias": "os-extended-services",
      "description": "Extended services support.",
      "links": [],
      "name": "ExtendedServices",
      "updated": "2014-01-10T00:00:00-00:00"
    },
    {
      "alias": "os-extended-snapshot-attributes",
      "description": "Extended SnapshotAttributes support.",
      "links": [],
      "name": "ExtendedSnapshotAttributes",
      "updated": "2012-06-19T00:00:00+00:00"
    },
    {
      "alias": "os-vol-image-meta",
      "description": "Show image metadata associated with the volume.",
      "links": [],
      "name": "VolumeImageMetadata",
      "updated": "2012-12-07T00:00:00+00:00"
    },
    {
      "alias": "os-quota-class-sets",
      "description": "Quota classes management support.",
      "links": [],
      "name": "QuotaClasses",
      "updated": "2012-03-12T00:00:00+00:00"
    },
    {
      "alias": "os-volume-transfer",
      "description": "Volume transfer management support.",
      "links": [],
      "name": "VolumeTransfer",
      "updated": "2013-05-29T00:00:00+00:00"
    },
    {
      "alias": "os-volume-manage",
      "description": "Allows existing backend storage to be 'managed' by Cinder.",
      "links": [],
      "name": "VolumeManage",
      "updated": "2014-02-10T00:00:00+00:00"
    },
    {
      "alias": "os-admin-actions",
      "description": "Enable admin actions.",
      "links": [],
      "name": "AdminActions",
      "updated": "2012-08-25T00:00:00+00:00"
    },
    {
      "alias": "os-services",
      "description": "Services support.",
      "links": [],
      "name": "Services",
      "updated": "2012-10-28T00:00:00-00:00"
    }
  ]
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
