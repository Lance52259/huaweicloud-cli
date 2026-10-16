# CinderListSnapshotsV3

查询云硬盘快照列表。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`GET /v3/{{project_id}}/snapshots`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    返回结果个数限制。
    
    最小值1，最大值1000，默认为1000。返回的结果中记录数不超过limit值。
    
    当租户所有的快照数量大于50个时，为了提升您的查询效率，建议查询的时候使用limit参数，并且参数值最大设置为50。查询示例：
    
    GET /v2/xxx/snapshots?limit=50，表示查询第1~50个快照。GET /v2/xxx/snapshots?offset=50&limit=50，表示查询第51~100个快照。
  --marker
    optional    string    query    分页查询的起始资源id，取值为上一页最后一条查询记录的资源id。
  --name
    optional    string    query    云硬盘快照名称，不支持模糊匹配。最大支持255个字节。
  --offset
    optional    integer    query    偏移量。
    
    >说明：
    >分页查询快照时使用，与limit配合使用。假如共有30个快照，设置offset为11，limit为10，即为从第12个快照开始查询，一次最多可读取10个快照
  --status
    optional    string    query    云硬盘快照状态，具体请参见[云硬盘快照状态](https://support.huaweicloud.com/api-evs/evs_04_0041.html)。
  --volume_id
    optional    string    query    云硬盘快照对应的卷ID。
```

## 请求示例

1. 执行 `hcloud EVS CinderListSnapshotsV3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EVS CinderListSnapshotsV3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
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
hcloud EVS CinderListSnapshotsV3 --cli-profile=profileName --cli-jsonInput=request.json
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
  snapshots.[N].created_at
    string    云硬盘快照创建时间。
    
    时间格式：UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  snapshots.[N].description
    string    云硬盘快照描述信息。
  snapshots.[N].id
    string    云硬盘快照ID。
  snapshots.[N].metadata.{*}
    string    云硬盘快照的元数据信息。
    
    如果元数据中包含__system__enableActive字段，则表示该快照为云服务器创建备份时自动生成的快照。
  snapshots.[N].name
    string    云硬盘快照名称
  snapshots.[N].size
    integer    云硬盘快照大小，单位为GB。
  snapshots.[N].status
    string    云硬盘快照状态，具体请参见[云硬盘快照状态](https://support.huaweicloud.com/api-evs/evs_04_0041.html)。
  snapshots.[N].update_at
    string    快照更新时间。
    
    时间格式：UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  snapshots.[N].volume_id
    string    快照所属的云硬盘ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "snapshots": [
    {
      "created_at": "2016-02-16T16:54:14.981520",
      "description": null,
      "id": "b836dc3d-4e10-4ea4-a34c-8f6b0460a583",
      "metadata": {},
      "name": "test01",
      "size": 1,
      "status": "available",
      "updated_at": null,
      "volume_id": "ba5730ea-8621-4ae8-b702-ff0ffc12c209"
    },
    {
      "created_at": "2016-02-16T16:54:19.475397",
      "description": null,
      "id": "83be494d-329e-4a78-8ac5-9af900f48b95",
      "metadata": {},
      "name": "test02",
      "size": 1,
      "status": "available",
      "updated_at": null,
      "volume_id": "ba5730ea-8621-4ae8-b702-ff0ffc12c209"
    },
    {
      "created_at": "2016-02-16T16:54:24.367414",
      "description": null,
      "id": "dd360f46-7593-4d35-8f2c-5566fd0bd79e",
      "metadata": {},
      "name": "test03",
      "size": 1,
      "status": "available",
      "updated_at": null,
      "volume_id": "ba5730ea-8621-4ae8-b702-ff0ffc12c209"
    },
    {
      "created_at": "2016-02-16T16:54:29.766740",
      "description": null,
      "id": "4c29796a-8cf4-4482-9afc-e66da9a81240",
      "metadata": {},
      "name": "test04",
      "size": 1,
      "status": "available",
      "updated_at": null,
      "volume_id": "ba5730ea-8621-4ae8-b702-ff0ffc12c209"
    }
  ],
  "snapshots_links": null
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
