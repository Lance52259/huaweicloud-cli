# CinderListVolumesV3

查询云硬盘列表。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`GET /v3/{{project_id}}/volumes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --availability_zone
    optional    string    query    AZ信息。
  --limit
    optional    integer    query    返回结果个数限制。
    
    最小值1，最大值1000，默认为1000。返回的结果中记录数不超过limit值。
    
    当租户所有的云硬盘数量大于50个时，为了提升您的查询效率，建议查询的时候使用limit参数，并且参数值最大设置为50。查询示例：
    
    GET /v2/xxx/volumes?limit=50，表示查询第1~50个云硬盘。GET /v2/xxx/volumes?offset=50&limit=50，表示查询第51~100个云硬盘。
  --marker
    optional    string    query    分页查询的起始资源id，取值为上一页最后一条查询记录的资源id。
  --metadata
    optional    string    query    云硬盘元数据。
  --name
    optional    string    query    云硬盘名称。最大支持255个字节。
  --offset
    optional    integer    query    偏移量
    
    偏移量为一个大于0小于磁盘总个数的整数，表示查询该偏移量后面的所有的云硬盘。
  --sort_dir
    optional    string    query    返回结果按照降序或升序排列，默认为“desc”。
    降序：desc
    升序：asc
  --sort_key
    optional    string    query    返回结果按该关键字排序，支持id，status，size，created_at等关键字，默认为“created_at”。
  --status
    optional    string    query    云硬盘状态，具体请参见[云硬盘状态](https://support.huaweicloud.com/api-evs/evs_04_0040.html)。
```

## 请求示例

1. 执行 `hcloud EVS CinderListVolumesV3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EVS CinderListVolumesV3 --skeleton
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
    "metadata": "value",
    "name": "value",
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "status": "value"
  }
}
```

```bash
hcloud EVS CinderListVolumesV3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  volumes.[N].id
    string    云硬盘ID。
  volumes.[N].links.[N].href
    string    对应的快捷链接。
  volumes.[N].links.[N].rel
    string    快捷链接标记名称。
  volumes.[N].name
    string    云硬盘名称。
  volumes_links.[N].href
    string    对应的快捷链接。
  volumes_links.[N].rel
    string    快捷链接标记名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "volumes": [
    {
      "id": "6b604cef-9bd8-4f5a-ae56-45839e6e1f0a",
      "links": [
        {
          "href": "https://volume.localdomain.com:8776/v2/dd14c6ac581f40059e27f5320b60bf2f/volumes/6b604cef-9bd8-4f5a-ae56-45839e6e1f0a",
          "rel": "self"
        },
        {
          "href": "https://volume.localdomain.com:8776/dd14c6ac581f40059e27f5320b60bf2f/volumes/6b604cef-9bd8-4f5a-ae56-45839e6e1f0a",
          "rel": "bookmark"
        }
      ],
      "name": "zjb_u25_test"
    },
    {
      "id": "2bce4552-9a7d-48fa-8484-abbbf64b206e",
      "links": [
        {
          "href": "https://volume.localdomain.com:8776/v2/dd14c6ac581f40059e27f5320b60bf2f/volumes/2bce4552-9a7d-48fa-8484-abbbf64b206e",
          "rel": "self"
        },
        {
          "href": "https://volume.localdomain.com:8776/dd14c6ac581f40059e27f5320b60bf2f/volumes/2bce4552-9a7d-48fa-8484-abbbf64b206e",
          "rel": "bookmark"
        }
      ],
      "name": "zjb_u25_test"
    },
    {
      "id": "3f1b98ec-a8b5-4e92-a727-88def62d5ad3",
      "links": [
        {
          "href": "https://volume.localdomain.com:8776/v2/dd14c6ac581f40059e27f5320b60bf2f/volumes/3f1b98ec-a8b5-4e92-a727-88def62d5ad3",
          "rel": "self"
        },
        {
          "href": "https://volume.localdomain.com:8776/dd14c6ac581f40059e27f5320b60bf2f/volumes/3f1b98ec-a8b5-4e92-a727-88def62d5ad3",
          "rel": "bookmark"
        }
      ],
      "name": "zjb_u25_test"
    }
  ],
  "volumes_links": [
    {
      "href": "https://volume.localdomain.com:8776/v2/dd14c6ac581f40059e27f5320b60bf2f/volumes?limit=3\u0026marker=3f1b98ec-a8b5-4e92-a727-88def62d5ad3",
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
