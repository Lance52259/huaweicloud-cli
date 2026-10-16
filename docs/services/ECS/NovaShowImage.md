# NovaShowImage

查询指定的镜像的详情信息。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`GET /v2.1/{{project_id}}/images/{{image_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --image_id
    required    string    path    镜像ID。
```

## 请求示例

```bash
hcloud ECS NovaShowImage --cli-profile=profileName --project_id=value --image_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  image.id
    string    镜像ID
  image.links.[N].href
    string    相应资源的链接。
  image.links.[N].rel
    string    有三种取值。self：自助链接包含版本链接的资源。立即链接后使用这些链接。bookmark：书签链接提供了一个永久资源的永久链接，该链接适合于长期存储。alternate：备用链接可以包含资源的替换表示形式。例如，OpenStack计算映像可能在OpenStack映像服务中有一个替代表示。
  image.name
    string    镜像名称
  image.metadata.{*}
    string    metadata键值对
  image.OS-EXT-IMG-SIZE:size
    integer    镜像大小。 大于0。
  image.minDisk
    integer    镜像要求的最小磁盘大小。 大于0。
  image.minRam
    integer    镜像要求的最小内存大小。 大于0。
  image.progress
    integer    镜像上传百分比。 大于0。
  image.status
    string    镜像状态
  image.created
    string    镜像创建时间。 ISO8601时间格式，例如：2013-06-09T06:42:18Z
  image.updated
    string    镜像更新时间。 ISO8601时间格式，例如：2013-06-09T06:42:18Z
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "image": {
    "OS-EXT-IMG-SIZE:size": 13167616,
    "created": "2015-12-27T02:52:24Z",
    "id": "17a1890b-0fa4-485e-8505-14e294017988",
    "links": [
      {
        "href": "https://compute.localdomain.com:8001/v2/719e9483f42d4784a089862ac4c3e8d0/images/17a1890b-0fa4-485e-8505-14e294017988",
        "rel": "self"
      },
      {
        "href": "https://compute.localdomain.com:8001/719e9483f42d4784a089862ac4c3e8d0/images/17a1890b-0fa4-485e-8505-14e294017988",
        "rel": "bookmark"
      },
      {
        "href": "https://https://image.az2.dc1.domainname.com:443/719e9483f42d4784a089862ac4c3e8d0/images/17a1890b-0fa4-485e-8505-14e294017988",
        "rel": "alternate",
        "type": "application/vnd.openstack.image"
      }
    ],
    "metadata": {
      "__os_type": "Linux",
      "__os_version": "CentOS 4.4 32bit",
      "describe": "",
      "file_format": "img",
      "file_name": "**.img",
      "hw_disk_bus": "scsi",
      "virtual_env_type": "KVM"
    },
    "minDisk": 0,
    "minRam": 0,
    "name": "cirror",
    "progress": 100,
    "status": "ACTIVE",
    "updated": "2015-12-27T02:52:25Z"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
