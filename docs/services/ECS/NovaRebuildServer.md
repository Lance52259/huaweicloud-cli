# NovaRebuildServer

重建弹性云服务器。

在不影响数据盘的情况下，支持使用原镜像或其他镜像重新创建弹性云服务器，也就是说，该接口支持更换操作系统。

该接口为社区原生接口，当前接口为保持defcore测试。

如需重装或切换操作系统，推荐使用ECS接口，详情请参见“重装弹性云服务器操作系统（安装Cloud-init）”和“切换弹性云服务器操作系统（安装Cloud-init）”。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`POST 05 /v2.1/{{project_id}}/servers/{{server_id}}/action`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --OpenStack-API-Version
    optional    string    header    微版本头
  --server_id
    required    string    path    云服务器ID。
  --rebuild.imageRef
    required    string    body    镜像ID或者镜像URL。
  --rebuild.OS-DCF:diskConfig
    optional    string    body    当前不支持该功能。
  --rebuild.adminPass
    optional    string    body    重建的弹性云服务器密码，不生效。
  --rebuild.metadata.{*}
    optional    string    body    重建后弹性云服务器的元数据。
  --rebuild.name
    optional    string    body    重建后弹性云服务器的名称。
    
    长度大于0小于255字节。
  --rebuild.preserve_ephemeral
    optional    boolean    body    是否保留临时磁盘。
    
    当前不支持该功能。
  --rebuild.user_data
    optional    string    body    扩展属性，字符串长度小于65535，且必须是base64加密的。
    
    微版本2.57支持
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ECS NovaRebuildServer --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ECS NovaRebuildServer --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "rebuild": {
      "OS-DCF:diskConfig": "string",
      "adminPass": "1qazXSW@",
      "imageRef": "3b8d6fef-af77-42ab-b8b7-5a7f0f0af8f2",
      "metadata": {
        "{*}": "value"
      },
      "name": "string",
      "preserve_ephemeral": true,
      "user_data": "string"
    }
  },
  "path": {
    "project_id": "value",
    "server_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ECS NovaRebuildServer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  server.status
    string    弹性云服务器状态，包括ACTIVE、REBOOT、HARD_REBOOT、REBUILD、MIGRATING、BUILD、SHUTOFF、RESIZE、VERIFY_RESIZE、ERROR、DELETED
  server.updated
    string    弹性云服务器更新时间
  server.hostId
    string    弹性云服务器所属host ID
  server.addresses.{*}.[N].addr
    string    IP地址。
  server.addresses.{*}.[N].version
    integer    IP地址类型，值为4或6。
    
    4：IP地址类型是IPv4
    6：IP地址类型是IPv6
  server.addresses.{*}.[N].OS-EXT-IPS-MAC:mac_addr
    string    扩展属性，MAC地址。
  server.addresses.{*}.[N].OS-EXT-IPS:type
    string    扩展属性，分配IP地址方式。
  server.links.[N].href
    string    相应资源的链接。
  server.links.[N].rel
    string    有三种取值。self：自助链接包含版本链接的资源。立即链接后使用这些链接。bookmark：书签链接提供了一个永久资源的永久链接，该链接适合于长期存储。alternate：备用链接可以包含资源的替换表示形式。例如，OpenStack计算映像可能在OpenStack映像服务中有一个替代表示。
  server.image.id
    string    镜像ID。
  server.image.links.[N].href
    string    相应资源的链接。
  server.image.links.[N].rel
    string    有三种取值。self：自助链接包含版本链接的资源。立即链接后使用这些链接。bookmark：书签链接提供了一个永久资源的永久链接，该链接适合于长期存储。alternate：备用链接可以包含资源的替换表示形式。例如，OpenStack计算映像可能在OpenStack映像服务中有一个替代表示。
  server.flavor.id
    string    云服务器类型ID。
    
    微版本2.47后不支持。
  server.flavor.links.[N].href
    string    相应资源的链接。
  server.flavor.links.[N].rel
    string    有三种取值。self：自助链接包含版本链接的资源。立即链接后使用这些链接。bookmark：书签链接提供了一个永久资源的永久链接，该链接适合于长期存储。alternate：备用链接可以包含资源的替换表示形式。例如，OpenStack计算映像可能在OpenStack映像服务中有一个替代表示。
  server.flavor.vcpus
    integer    该云服务器规格对应的CPU核数。
    
    在微版本2.47后支持。
  server.flavor.ram
    integer    该云服务器规格对应的内存大小，单位为MB。
    
    在微版本2.47后支持。
  server.flavor.disk
    integer    该云服务器规格对应要求系统盘大小，0为不限制。
    
    在微版本2.47后支持。
  server.flavor.ephemeral
    integer    未使用。
    
    在微版本2.47后支持。
  server.flavor.swap
    integer    未使用。
    
    在微版本2.47后支持。
  server.flavor.original_name
    string    云服务器规格名称。
    
    在微版本2.47后支持。
  server.flavor.extra_specs.{*}
    string    flavor扩展字段。
    
    在微版本2.47后支持。
  server.id
    string    弹性云服务器ID，UUID格式。
  server.user_id
    string    创建弹性云服务器的用户uuid
  server.name
    string    弹性云服务器名称
  server.tenant_id
    string    弹性云服务器所属租户uuid
  server.OS-DCF:diskConfig
    string    扩展属性， diskConfig的类型
    
    - MANUAL，镜像空间不会扩展。
    - AUTO，系统盘镜像空间会自动扩展为与flavor大小一致。
  server.accessIPv4
    string    已废弃
  server.accessIPv6
    string    已废弃
  server.progress
    string    弹性云服务器进度
  server.metadata.{*}
    string    弹性云服务器元数据
  server.adminPass
    string    Windows弹性云服务器Administrator用户的密码。
  server.created
    string    云服务器创建时间。时间格式例如：2019-05-22T03:19:19Z
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "server": {
    "OS-DCF:diskConfig": "MANUAL",
    "accessIPv4": "",
    "accessIPv6": "",
    "addresses": {
      "443dd9e3-c165-4764-ad92-b17fcf12a3eb": [
        {
          "addr": "192.168.0.119",
          "version": 4
        }
      ]
    },
    "adminPass": "qGVjnEjY3ZoY",
    "created": "2016-09-19T01:13:26Z",
    "flavor": {
      "id": "normal1",
      "links": [
        {
          "href": "https://172.30.32.132:443/7459f9935ed2422eb9800fea1d4d9378/flavors/normal1",
          "rel": "bookmark"
        }
      ]
    },
    "hostId": "fd16ebd9c2629e8595875cc1e1400fa67f392431d7937fcc9cf37671",
    "id": "ea681a24-9b24-4f49-98ef-8e1f73acf19e",
    "image": {
      "id": "3ed456f5-3d8f-4383-a6c9-312032afcd1a",
      "links": [
        {
          "href": "https://172.30.32.132:443/7459f9935ed2422eb9800fea1d4d9378/images/3ed456f5-3d8f-4383-a6c9-312032afcd1a",
          "rel": "bookmark"
        }
      ]
    },
    "links": [
      {
        "href": "https://172.30.32.132:443/v2/7459f9935ed2422eb9800fea1d4d9378/servers/ea681a24-9b24-4f49-98ef-8e1f73acf19e",
        "rel": "self"
      },
      {
        "href": "https://172.30.32.132:443/7459f9935ed2422eb9800fea1d4d9378/servers/ea681a24-9b24-4f49-98ef-8e1f73acf19e",
        "rel": "bookmark"
      }
    ],
    "metadata": {
      "name": "rebuildName"
    },
    "name": "rebuildName",
    "progress": 0,
    "status": "REBUILD",
    "tenant_id": "7459f9935ed2422eb9800fea1d4d9378",
    "updated": "2016-09-19T07:22:05Z",
    "user_id": "ed2965d80d394be0b41e56f50ac650ca"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
