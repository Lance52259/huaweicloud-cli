# NovaListImagesDetails

查询详细的镜像信息列表。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`GET /v2.1/{{project_id}}/images/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --changes-since
    optional    string    query    过滤在changes-since时间之后更新过的镜像。ISO8601时间格式，例如：2013-06-09T06:42:18Z。
  --limit
    optional    string    query    每页显示的条目数量，当limit超过nova配置的每页最大显示数量时，response将响应错误码403。
  --marker
    optional    string    query    取值为上一页数据的最后一条记录的id，当marker参数为无效id时，response将相应错误码400。
  --minDisk
    optional    integer    query    镜像要求的最小磁盘大小，单位GB。
  --minRam
    optional    integer    query    镜像要求的最小内存大小，单位MB。
  --name
    optional    string    query    镜像名称。
  --status
    optional    string    query    镜像状态。
    
    不支持使用“deleted”状态过滤查询，且指定的状态必须是镜像在glance中的状态。
```

## 请求示例

1. 执行 `hcloud ECS NovaListImagesDetails --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ECS NovaListImagesDetails --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "changes-since": "value",
    "limit": "value",
    "marker": "value",
    "minDisk": 1,
    "minRam": 1,
    "name": "value",
    "status": "value"
  }
}
```

```bash
hcloud ECS NovaListImagesDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  images.[N].id
    string    镜像ID
  images.[N].links.[N].href
    string    相应资源的链接。
  images.[N].links.[N].rel
    string    有三种取值。self：自助链接包含版本链接的资源。立即链接后使用这些链接。bookmark：书签链接提供了一个永久资源的永久链接，该链接适合于长期存储。alternate：备用链接可以包含资源的替换表示形式。例如，OpenStack计算映像可能在OpenStack映像服务中有一个替代表示。
  images.[N].name
    string    镜像名称
  images.[N].metadata.{*}
    string    metadata键值对
  images.[N].OS-EXT-IMG-SIZE:size
    integer    镜像大小。 大于0。
  images.[N].minDisk
    integer    镜像要求的最小磁盘大小。 大于0。
  images.[N].minRam
    integer    镜像要求的最小内存大小。 大于0。
  images.[N].progress
    integer    镜像上传百分比。 大于0。
  images.[N].status
    string    镜像状态
  images.[N].created
    string    镜像创建时间。 ISO8601时间格式，例如：2013-06-09T06:42:18Z
  images.[N].updated
    string    镜像更新时间。 ISO8601时间格式，例如：2013-06-09T06:42:18Z
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "images": [
    {
      "OS-EXT-IMG-SIZE:size": 20578304,
      "created": "2014-02-10T17:05:01Z",
      "id": "ee10f19c-503c-44af-af2f-73d5e42f7a17",
      "links": [
        {
          "href": "http://172.25.150.84:8774/v2/d9ebe43510414ef590a4aa158605329e/images/ee10f19c-503c-44af-af2f-73d5e42f7a17",
          "rel": "self"
        },
        {
          "href": "http://172.25.150.84:8774/d9ebe43510414ef590a4aa158605329e/images/ee10f19c-503c-44af-af2f-73d5e42f7a17",
          "rel": "bookmark"
        },
        {
          "href": "http://172.25.150.84:9292/d9ebe43510414ef590a4aa158605329e/images/ee10f19c-503c-44af-af2f-73d5e42f7a17",
          "rel": "alternate",
          "type": "application/vnd.openstack.image"
        }
      ],
      "metadata": {
        "clean_attempts": "3",
        "image_location": "snapshot",
        "image_state": "available",
        "image_type": "snapshot",
        "instance_type_ephemeral_gb": "0",
        "instance_type_flavorid": "6",
        "instance_type_id": "7",
        "instance_type_memory_mb": "256",
        "instance_type_name": "wj.ssd",
        "instance_type_root_gb": "2",
        "instance_type_rxtx_factor": "1.0",
        "instance_type_swap": "0",
        "instance_type_vcpus": "1",
        "instance_uuid": "b600b5b1-ed8c-4814-aefa-8b903c894c20",
        "os_type": "None",
        "owner_id": "d9ebe43510414ef590a4aa158605329e",
        "user_id": "74fe4ff0674b434b8a274077d8106c5b"
      },
      "minDisk": 2,
      "minRam": 0,
      "name": "image1",
      "progress": 100,
      "server": {
        "id": "b600b5b1-ed8c-4814-aefa-8b903c894c20",
        "links": [
          {
            "href": "http://172.25.150.84:8774/v2/d9ebe43510414ef590a4aa158605329e/servers/b600b5b1-ed8c-4814-aefa-8b903c894c20",
            "rel": "self"
          },
          {
            "href": "http://172.25.150.84:8774/d9ebe43510414ef590a4aa158605329e/servers/b600b5b1-ed8c-4814-aefa-8b903c894c20",
            "rel": "bookmark"
          }
        ]
      },
      "status": "ACTIVE",
      "updated": "2014-02-10T17:05:07Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
