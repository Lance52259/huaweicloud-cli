# ListSnapshots

查询云硬盘快照详细列表信息。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/cloudsnapshots/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --availability_zone
    optional    string    query    快照所属云硬盘的可用区。
  --dedicated_storage_id
    optional    string    query    专属存储ID。
  --dedicated_storage_name
    optional    string    query    专属存储的名称。
  --enterprise_project_id
    optional    string    query    指定企业项目id进行过滤。
    传入“all_granted_eps”，代表查询权限范围内的所有企业项目下的云硬盘。
    > 说明：
    > 
    > 关于企业项目ID的获取及企业项目特性的详细信息，请参考："[企业管理用户指南](https://support.huaweicloud.com/usermanual-em/zh-cn_topic_0123692049.html)"。
  --id
    optional    string    query    指定快照id进行过滤。可以传入多个id过滤查询，格式：id=id1&id=id2&id=id3
  --limit
    optional    integer    query    返回结果个数限制，值为大于0的整数。默认值为1000。
  --name
    optional    string    query    云硬盘快照名称。最大支持255个字节。
  --offset
    optional    integer    query    偏移量。 说明:分页查询快照时使用，与limit配合使用。假如共有30个快照，设置offset为11，limit为10，即为从第12个快照开始查询，一次最多可读取10个快照。
  --service_type
    optional    string    query    服务类型。仅支持EVS、DSS、DESS。
  --status
    optional    string    query    云硬盘快照状态，具体请参见A.3 云硬盘快照状态。
  --volume_id
    optional    string    query    快照所属云硬盘的ID。
```

## 请求示例

1. 执行 `hcloud EVS ListSnapshots --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EVS ListSnapshots --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "availability_zone": "value",
    "dedicated_storage_id": "value",
    "dedicated_storage_name": "value",
    "enterprise_project_id": "value",
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "service_type": "value",
    "status": "value",
    "volume_id": "value"
  }
}
```

```bash
hcloud EVS ListSnapshots --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    快照的总数量，不受limi参数的影响。
  snapshots.[N].id
    string    云硬盘快照ID。
  snapshots.[N].status
    string    云硬盘快照的状态。
  snapshots.[N].name
    string    云硬盘快照名称。
  snapshots.[N].description
    string    云硬盘快照描述信息。
  snapshots.[N].created_at
    string    云硬盘快照创建时间。
  snapshots.[N].updated_at
    string    云硬盘快照更新时间。
  snapshots.[N].metadata.{*}
    string    云硬盘快照的元数据信息。
  snapshots.[N].volume_id
    string    快照所属的云硬盘。
  snapshots.[N].size
    integer    云硬盘快照大小。
  snapshots.[N].os-extended-snapshot-attributes:project_id
    string    项目ID。
  snapshots.[N].os-extended-snapshot-attributes:progress
    string    快照进度。
  snapshots.[N].dedicated_storage_id
    string    专属存储ID。
  snapshots.[N].dedicated_storage_name
    string    专属存储名称。
  snapshots.[N].service_type
    string    服务类型。
  snapshots_links.[N].href
    string    对应的快捷链接。
  snapshots_links.[N].rel
    string    快捷链接标记名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 3,
  "snapshots": [
    {
      "created_at": "2018-05-30T03:14:44.457975",
      "dedicated_storage_id": null,
      "dedicated_storage_name": null,
      "description": null,
      "id": "fc05d5d7-7e99-42fb-b6f2-9ddd1b990e67",
      "metadata": {},
      "name": "test03",
      "os-extended-snapshot-attributes:progress": "100%",
      "os-extended-snapshot-attributes:project_id": "20a68d6b7a124ae2b6b8a22046ee5966",
      "service_type": "EVS",
      "size": 1,
      "status": "available",
      "updated_at": "2018-06-06T10:58:47.349051",
      "volume_id": "f687bd70-37b3-4f00-a900-0ba1cfaa5196"
    }
  ],
  "snapshots_links": [
    {
      "href": "https://{endpoint}/v2/20a68d6b7a124ae2b6b8a22046ee5966/cloudsnapshots/detail?limit=1\u0026marker=fc05d5d7-7e99-42fb-b6f2-9ddd1b990e67",
      "rel": "next"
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
