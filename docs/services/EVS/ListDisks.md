# ListDisks

查询所有云硬盘的概要列表。该接口已废弃，请使用性能更佳的接口。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/cloudvolumes`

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
    optional    integer    query    返回结果个数限制。默认值为1000。
  --marker
    optional    string    query    取值为上一页数据的最后一条记录的id，返回值为该项后面的项。取值为上一页数据的最后一条记录的id，返回值为该项后面的项。
  --name
    optional    string    query    云硬盘名称。
  --sort_dir
    optional    string    query    降序或升序，分别对应desc和asc，默认为“desc”。
  --sort_key
    optional    string    query    返回结果按该关键字排序（支持id，status，size，created_at等关键字，默认为“created_at”）。
  --status
    optional    string    query    云硬盘状态。
```

## 请求示例

1. 执行 `hcloud EVS ListDisks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EVS ListDisks --skeleton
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
    "sort_dir": "value",
    "sort_key": "value",
    "status": "value"
  }
}
```

```bash
hcloud EVS ListDisks --cli-profile=profileName --cli-jsonInput=request.json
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
    string    云硬盘的名称。最大支持255个字节。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "volumes": [
    {
      "id": "e6cf4401-15f6-44bd-ae2b-cff4dc9523e6",
      "links": [
        {
          "href": "https://volume.az0.dc1.domainname.com/v2/cd631140887d4b6e9c786b67a6dd4c02/volumes/e6cf4401-15f6-44bd-ae2b-cff4dc9523e6",
          "rel": "self"
        },
        {
          "href": "https://volume.az0.dc1.domainname.com/cd631140887d4b6e9c786b67a6dd4c02/volumes/e6cf4401-15f6-44bd-ae2b-cff4dc9523e6",
          "rel": "bookmark"
        }
      ],
      "name": "hallo5"
    },
    {
      "id": "4c5e8203-f70e-4717-90cd-4a8f636888d1",
      "links": [
        {
          "href": "https://volume.az0.dc1.domainname.com/v2/cd631140887d4b6e9c786b67a6dd4c02/volumes/4c5e8203-f70e-4717-90cd-4a8f636888d1",
          "rel": "self"
        },
        {
          "href": "https://volume.az0.dc1.domainname.com/cd631140887d4b6e9c786b67a6dd4c02/volumes/4c5e8203-f70e-4717-90cd-4a8f636888d1",
          "rel": "bookmark"
        }
      ],
      "name": "hallo4"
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
