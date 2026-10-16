# NovaUpdateServer

修改云服务器信息，目前支持修改云服务器名称及描述。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`PUT /v2.1/{{project_id}}/servers/{{server_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --OpenStack-API-Version
    optional    string    header    微版本头
  --server_id
    required    string    path    云服务器ID。
  --server.description
    optional    string    body    对虚拟机的任意描述，最大255字节。
    
    2.19版本新增
  --server.name
    optional    string    body    修改后的云服务器名称, 长度大于0小于256
```

## 请求示例

1. 执行 `hcloud ECS NovaUpdateServer --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ECS NovaUpdateServer --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "server": {
      "description": "value",
      "name": "value"
    }
  },
  "path": {
    "project_id": "value",
    "server_id": "value"
  }
}
```

```bash
hcloud ECS NovaUpdateServer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  server.tenant_id
    string    项目ID。
  server.image
    string    镜像ID。
  server.accessIPv4
    string    预留属性。
  server.accessIPv6
    string    预留属性。
  server.metadata.{*}
    string    云服务器元数据。
  server.addresses.{*}.[N].addr
    string    IP地址。
  server.addresses.{*}.[N].version
    integer    IP地址类型，值为4或6。
    
    4：IP地址类型是IPv4
    6：IP地址类型是IPv6
  server.created
    string    云服务器创建时间。
  server.hostId
    string    云服务器对应的主机ID。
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
  server.OS-DCF:diskConfig
    string    扩展属性，磁盘配置方式。对镜像启动云服务器生效。
  server.user_id
    string    云服务器所属用户ID。
  server.name
    string    云服务器名称。
  server.progress
    integer    预留属性
  server.links.[N].href
    string    相应资源的链接。
  server.links.[N].rel
    string    有三种取值。self：自助链接包含版本链接的资源。立即链接后使用这些链接。bookmark：书签链接提供了一个永久资源的永久链接，该链接适合于长期存储。alternate：备用链接可以包含资源的替换表示形式。例如，OpenStack计算映像可能在OpenStack映像服务中有一个替代表示。
  server.id
    string    云服务器唯一标识。
  server.updated
    string    云服务器上一次更新时间。
    
    时间格式例如：2019-05-22T03:19:19Z
  server.locked
    boolean    当云服务器被锁时为True，否则为False。
    
    微版本2.9后支持
  server.description
    string    弹性云服务器的描述信息。
    
    微版本2.19后支持
  server.tags.[N]
    array<string>    云服务器的标签列表。
    
    微版本2.26后支持，如果不使用微版本查询，响应中无tags字段。
    
    系统近期对标签功能进行了升级，升级后，返回的tag值遵循如下规则：
    
    - key与value使用“=”连接，如“key=value”。
    - 如果value为空字符串，则仅返回key。
    - key与value使用“=”连接，如“key=value”。
    - 如果value为空字符串，则仅返回key。
  server.status
    string    云服务器当前状态信息。
    
    取值范围： ACTIVE， BUILD，DELETED，ERROR，HARD_REBOOT，MIGRATING，REBOOT，RESIZE，REVERT_RESIZE，SHELVED，SHELVED_OFFLOADED，SHUTOFF，UNKNOWN，VERIFY_RESIZE
    
    弹性云服务器状态说明请参考[云服务器状态](https://support.huaweicloud.com/api-ecs/ecs_08_0002.html)
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "server": {
    "OS-DCF:diskConfig": "MANUAL",
    "accessIPv4": "",
    "accessIPv6": "",
    "addresses": {
      "03be5c1e-e05d-4905-a105-c3bd9b730bdc": [
        {
          "addr": "192.168.0.72",
          "version": 4
        }
      ]
    },
    "created": "2018-05-17T03:15:48Z",
    "flavor": {
      "id": "c3.1U1G",
      "links": [
        {
          "href": "https://None/7910a6e50b80402ba028c8d96c1b31fe/flavors/c3.1U1G",
          "rel": "bookmark"
        }
      ]
    },
    "hostId": "7dc82f6b1d406200fc63e395cf4829cbffcb49de0e9c75c5773f201f",
    "id": "1a19ef4f-be0a-4526-bf2f-14b4464d536a",
    "image": "",
    "links": [
      {
        "href": "https://None/v2/7910a6e50b80402ba028c8d96c1b31fe/servers/1a19ef4f-be0a-4526-bf2f-14b4464d536a",
        "rel": "self"
      },
      {
        "href": "https://None/7910a6e50b80402ba028c8d96c1b31fe/servers/1a19ef4f-be0a-4526-bf2f-14b4464d536a",
        "rel": "bookmark"
      }
    ],
    "metadata": {},
    "name": "new-server-test",
    "progress": 0,
    "status": "ACTIVE",
    "tenant_id": "7910a6e50b80402ba028c8d96c1b31fe",
    "updated": "2018-05-21T00:36:27Z",
    "user_id": "d698a78532ca430f8daec1858f2b500e"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
