# CinderListVolumeTransfersDetailsV3

查询当前租户下所有云硬盘的过户记录列表的详细信息，比如过户记录创建时间、ID 以及名称等信息

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`GET /v3/{{project_id}}/os-volume-transfer/detail`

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
  --offset
    optional    integer    query    偏移量，偏移量为一个大于0小于云硬盘过户记录总个数的整数，表示查询该偏移量后面的所有的云硬盘过户记录。
```

## 请求示例

```bash
hcloud EVS CinderListVolumeTransfersDetailsV3 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  transfers.[N].created_at
    string    云硬盘过户记录的创建时间。
    
    时间格式：UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  transfers.[N].id
    string    云硬盘过户记录的ID。
  transfers.[N].links.[N].href
    string    对应的快捷链接。
  transfers.[N].links.[N].rel
    string    快捷链接标记名称。
  transfers.[N].name
    string    云硬盘过户记录的名称。
  transfers.[N].volume_id
    string    云硬盘ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "transfers": [
    {
      "created_at": "2015-02-25T03:56:53.081642",
      "id": "cac5c677-73a9-4288-bb9c-b2ebfb547377",
      "links": [
        {
          "href": "https://localhost/v2/firstproject/os-volume-transfer/1",
          "rel": "self"
        },
        {
          "href": "https://localhost/firstproject/os-volume-transfer/1",
          "rel": "bookmark"
        }
      ],
      "name": "first volume transfer",
      "volume_id": "894623a6-e901-4312-aa06-4275e6321cce"
    },
    {
      "created_at": "2015-03-25T03:56:53.081642",
      "id": "f26c0dee-d20d-4e80-8dee-a8d91b9742a1",
      "links": [
        {
          "href": "https://localhost/v2/firstproject/os-volume-transfer/2",
          "rel": "self"
        },
        {
          "href": "https://localhost/firstproject/os-volume-transfer/2",
          "rel": "bookmark"
        }
      ],
      "name": "second volume transfer",
      "volume_id": "673db275-379f-41af-8371-e1652132b4c1"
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
