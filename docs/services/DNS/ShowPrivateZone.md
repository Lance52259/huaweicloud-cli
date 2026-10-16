# ShowPrivateZone

当您的内网域名创建成功后，您可以通过调用此接口查询单个内网域名信息，包括域名、ID、状态、记录集个数、企业项目、标签、TTL、创建时间、修改时间、描述等。

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`GET 04 /v2/zones/{{zone_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --zone_id
    required    string    path    **参数解释：**
    域名ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud DNS ShowPrivateZone --cli-profile=profileName --zone_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释：**
    域名的ID，UUID形式的一个资源标识。
    **取值范围：**
    不涉及。
  name
    string    **参数解释：**
    域名。
    **取值范围：**
    不涉及。
  description
    string    **参数解释：**
    域名的描述信息。
    **取值范围：**
    长度不超过255个字符。
  email
    string    **参数解释：**
    管理该域名的管理员邮箱，用于生成该域名的SOA记录。
    **取值范围：**
    不涉及。
  zone_type
    string    **参数解释：**
    域名类型。
    **取值范围：**
    private：内网域名。
  ttl
    integer    **参数解释：**
    该域名下SOA记录中的有效缓存时间，以秒为单位。
    **取值范围：**
    1~2147483647。
  serial
    integer    **参数解释：**
    该域名下SOA记录中用于标识域名文件变更的序列值，用于主从节点同步。
    **取值范围：**
    不涉及。
  status
    string    **参数解释：**
    内网域名状态。
    **取值范围：**
    - ACTIVE：正常
    - PENDING_CREATE：创建中
    - PENDING_UPDATE：更新中
    - PENDING_DELETE：删除中
    - PENDING_FREEZE：冻结中
    - FREEZE：冻结
    - ILLEGAL：违规冻结
    - POLICE：公安冻结
    - PENDING_DISABLE：暂停中
    - DISABLE：暂停
    - ERROR：失败
  record_num
    integer    **参数解释：**
    该域名下的记录集个数。
    **取值范围：**
    不涉及。
  pool_id
    string    **参数解释：**
    托管该域名的pool，由系统分配。
    **取值范围：**
    不涉及。
  project_id
    string    **参数解释：**
    域名所属的项目ID。
    **取值范围：**
    不涉及。
  created_at
    string    **参数解释：**
    域名的创建时间。
    格式：yyyy-MM-dd'T'HH:mm:ss.SSS。
    **取值范围：**
    不涉及。
  updated_at
    string    **参数解释：**
    域名的最近一次修改时间。
    格式：yyyy-MM-dd'T'HH:mm:ss.SSS。
    **取值范围：**
    不涉及。
  links.self
    string    **参数解释：**
    当前页面的链接。
    **取值范围：**
    不涉及。
  links.next
    string    **参数解释：**
    下一页的链接。
    **取值范围：**
    不涉及。
  masters.[N]
    array<string>    **参数解释：**
    主从模式中，从DNS服务器获取DNS信息。
    **取值范围：**
    不涉及。
  routers.[N].router_id
    string    关联VPC的ID。
  routers.[N].router_region
    string    关联VPC所在的region。
  routers.[N].status
    string    **参数解释：**
    资源状态。
    **取值范围：**
    - ACTIVE：正常
    - PENDING_CREATE：创建中
    - PENDING_DELETE：删除中
    - ERROR：失败
  proxy_pattern
    string    **参数解释：**
    内网域名的子域名递归解析代理模式。
    **取值范围：**
    - AUTHORITY：当前域名未开启递归解析代理
    - RECURSIVE：当前域名已开启递归解析代理
  enterprise_project_id
    string    **参数解释：**
    域名所属的企业项目ID。可以使用该字段过滤企业项目下的域名。
    **取值范围：**
    最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。“0”表示默认企业项目。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": "2017-04-22T08:17:08.997",
  "description": "This is an example zone.",
  "email": "xx@example.com",
  "enterprise_project_id": "0",
  "id": "ff8080825b8fc86c015b94bc6f8712c3",
  "links": {
    "self": "https://Endpoint/v2/zones/ff8080825b8fc86c015b94bc6f8712c3"
  },
  "masters": [],
  "name": "example.com.",
  "pool_id": "ff8080825ab738f4015ab7513298010e",
  "project_id": "e55c6f3dc4e34c9f86353b664ae0e70c",
  "proxy_pattern": "AUTHORITY",
  "record_num": 2,
  "routers": [
    {
      "router_id": "19664294-0bf6-4271-ad3a-94b8c79c6558",
      "router_region": "xx",
      "status": "ACTIVE"
    },
    {
      "router_id": "f0791650-db8c-4a20-8a44-a06c6e24b15b",
      "router_region": "xx",
      "status": "ACTIVE"
    }
  ],
  "serial": 0,
  "status": "ACTIVE",
  "ttl": 300,
  "updated_at": "2017-04-22T08:17:09.997",
  "zone_type": "private"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
