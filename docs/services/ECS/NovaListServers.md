# NovaListServers

查询云服务器信息列表。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`GET /v2.1/{{project_id}}/servers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --OpenStack-API-Version
    optional    string    header    微版本头
  --changes-since
    optional    string    query    云服务器上次更新状态的时间戳信息。格式符合ISO 8601，例如：
    
    CCYY-MM-DDThh:mm:ss+/-hh:mm
    
    > 说明：
    > 
    > 可以查询到“deleted”状态的弹性云服务器。
  --flavor
    optional    string    query    云服务器类型ID。
  --host
    optional    string    query    主机节点名称。
  --image
    optional    string    query    镜像ID。
    
    在使用image作为条件过滤时，不能同时支持其他过滤条件和分页条件。如果同时指定image及其他条件，则以image条件为准；当条件不含image时，接口功能不受限制。
  --ip
    optional    string    query    IPv4地址过滤结果，匹配规则为模糊匹配。
  --limit
    optional    integer    query    查询返回云服务器数量限制。
  --marker
    optional    string    query    从marker指定的云服务器ID的下一条数据开始查询。
  --name
    optional    string    query    云服务器名称。
  --not-tags
    optional    string    query    查询tag字段中不包含该值的云服务器，值为标签的Key。
    
    > 说明：
    > 
    > 系统近期对标签功能进行了升级。如果之前添加的Tag为“Key.Value”的形式，则查询的时候需要使用“Key”来查询。
    > 
    > 例如：之前添加的tag为“a.b”,则升级后，查询时需使用“not-tags=a”。
  --reservation_id
    optional    string    query    批量创建弹性云服务器时，指定返回的ID，用于查询本次批量创建的弹性云服务器。
  --sort_key
    optional    string    query    查询结果按弹性云服务器属性排序，默认排序顺序为created_at逆序。
  --status
    optional    string    query    云服务器状态。
    
    取值范围： ACTIVE， BUILD，DELETED，ERROR，HARD_REBOOT，MIGRATING，REBOOT，RESIZE，REVERT_RESIZE，SHELVED，SHELVED_OFFLOADED，SHUTOFF，UNKNOWN，VERIFY_RESIZE
    其中DELETED 状态虚拟机只有管理员有权限查
    直到2.37微版本，非上面范围的status字段将返回空列表，2.38之后的微版本，将返回400错误。
    
    云服务器状态说明请参考[云服务器状态](https://support.huaweicloud.com/api-ecs/ecs_08_0002.html)。
  --tags
    optional    string    query    云服务器标签。
```

## 请求示例

1. 执行 `hcloud ECS NovaListServers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ECS NovaListServers --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "changes-since": "value",
    "flavor": "value",
    "host": "value",
    "image": "value",
    "ip": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "not-tags": "value",
    "reservation_id": "value",
    "sort_key": "value",
    "status": "value",
    "tags": "value"
  }
}
```

```bash
hcloud ECS NovaListServers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  servers.[N].name
    string    云服务器名称。
  servers.[N].id
    string    云服务器唯一标识。
  servers.[N].links.[N].href
    string    相应资源的链接。
  servers.[N].links.[N].rel
    string    有三种取值。self：自助链接包含版本链接的资源。立即链接后使用这些链接。bookmark：书签链接提供了一个永久资源的永久链接，该链接适合于长期存储。alternate：备用链接可以包含资源的替换表示形式。例如，OpenStack计算映像可能在OpenStack映像服务中有一个替代表示。
  servers_links.[N].href
    string    相应资源的链接。
  servers_links.[N].rel
    string    对应快捷链接。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "servers": [
    {
      "id": "616fb98f-46ca-475e-917e-2563e5a8cd19",
      "links": [
        {
          "href": "http://openstack.example.com/v2/openstack/servers/616fb98f-46ca-475e-917e-2563e5a8cd19",
          "rel": "self"
        },
        {
          "href": "http://openstack.example.com/openstack/servers/616fb98f-46ca-475e-917e-2563e5a8cd19",
          "rel": "bookmark"
        }
      ],
      "name": "new-server-test"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
