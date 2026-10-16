# CinderListSnapshotsDetails

查询云硬盘快照详细列表信息。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/snapshots/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --availability_zone
    optional    string    query    云硬盘快照对应的云硬盘所在的可用区。
  --limit
    optional    integer    query    返回结果个数限制。
    
    最小值1，最大值1000，默认为1000。返回的结果中记录数不超过limit值。
    
    当租户所有的快照数量大于50个时，为了提升您的查询效率，建议查询的时候使用limit参数，并且参数值最大设置为50。查询示例：
    
    GET /v2/xxx/snapshots/detail?limit=50，表示查询第1~50个快照。GET /v2/xxx/snapshots/detail?offset=50&limit=50，表示查询第51~100个快照。
  --marker
    optional    string    query    分页查询的起始资源id，取值为上一页最后一条查询记录的资源id。
  --name
    optional    string    query    云硬盘快照名称。最大支持255个字节。
  --offset
    optional    integer    query    偏移量。
    
    >说明：
    >分页查询快照时使用，与limit配合使用。假如共有30个快照，
    >设置offset为11，limit为10，即为从第12个快照开始查询，
    >一次最多可读取10个快照。
  --status
    optional    string    query    云硬盘快照状态，具体请参见[云硬盘快照状态](https://support.huaweicloud.com/api-evs/evs_04_0041.html)。
  --volume_id
    optional    string    query    云硬盘快照对应的云硬盘ID。
```

## 请求示例

1. 执行 `hcloud EVS CinderListSnapshotsDetails --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EVS CinderListSnapshotsDetails --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "availability_zone": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "offset": 1,
    "status": "value",
    "volume_id": "value"
  }
}
```

```bash
hcloud EVS CinderListSnapshotsDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  snapshots_links.[N].href
    string    对应的快捷链接。
  snapshots_links.[N].rel
    string    快捷链接标记名称。
  snapshots.[N].id
    string    云硬盘快照ID。
  snapshots.[N].name
    string    云硬盘快照名称。
    
    名称以autobk_snapshot_为前缀的快照是创建云硬盘备份时系统自动创建的，请不要进行“删除云硬盘快照”和“回滚快照到云硬盘”操作。
  snapshots.[N].description
    string    云硬盘快照描述信息。
  snapshots.[N].created_at
    string    云硬盘快照创建时间。
    
    时间格式：UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  snapshots.[N].update_at
    string    云硬盘快照更新时间
  snapshots.[N].metadata.{*}
    string    云硬盘快照的元数据信息
  snapshots.[N].volume_id
    string    快照所属的云硬盘ID。
  snapshots.[N].size
    string    云硬盘快照大小，单位为GB。
  snapshots.[N].status
    string    云硬盘快照的状态，具体请参见[云硬盘快照状态](https://support.huaweicloud.com/api-evs/evs_04_0041.html)。
  snapshots.[N].os-extended-snapshot-attributes:progress
    string    预留属性。
  snapshots.[N].os-extended-snapshot-attributes:project_id
    string    租户ID。租户ID就是项目ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "snapshots": [
    {
      "created_at": "2013-06-19T07:15:29.000000",
      "description": null,
      "id": "6cd26877-3ca3-4f4e-ae2a-38cc3d6183fa",
      "metadata": {},
      "name": "name_xx2-snap",
      "os-extended-snapshot-attributes:progress": "100%",
      "os-extended-snapshot-attributes:project_id": "d6c277ba8820452e83df36f33c9fa561",
      "size": 5,
      "status": "available",
      "updated_at": null,
      "volume_id": "ae11e59c-bd56-434a-a00c-04757e1c066d"
    },
    {
      "created_at": "2013-06-19T09:08:08.000000",
      "description": null,
      "id": "b3253e26-5c37-48dd-8bf2-8795dd1e848f",
      "metadata": {},
      "name": "name_xx2-snap",
      "os-extended-snapshot-attributes:progress": "100%",
      "os-extended-snapshot-attributes:project_id": "d6c277ba8820452e83df36f33c9fa561",
      "size": 5,
      "status": "available",
      "updated_at": null,
      "volume_id": "ae11e59c-bd56-434a-a00c-04757e1c066d"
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
