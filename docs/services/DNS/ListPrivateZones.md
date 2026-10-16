# ListPrivateZones

当您的内网域名创建成功后，您可以通过调用此接口查询单个内网域名信息，包括域名、ID、状态、记录集个数、企业项目、标签、TTL、创建时间、修改时间、描述等。

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`GET /v2/zones`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --type
    required    string    query    **参数解释：**
    待查询域名的类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    private：内网域名
    **默认取值：**
    不涉及。
  --enterprise_project_id
    optional    string    query    **参数解释：**
    域名所属的企业项目ID。可以使用该字段过滤企业项目下的域名。
    **约束限制：**
    不涉及。            
    **取值范围：**
    最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。“0”表示默认企业项目。
    **默认取值：**
    0
  --id
    optional    string    query    **参数解释：**
    域名ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --limit
    optional    integer    query    **参数解释：**
    分页查询时配置每页返回的资源个数。
    **约束限制：**
    不涉及。
    **取值范围：**
    0~500。
    **默认取值：**
    500
  --marker
    optional    string    query    **参数解释：**
    分页查询的起始资源ID。
    - 查询第一页时，设置为空。
    - 查询下一页时，设置为上一页最后一条资源的ID。
    
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --name
    optional    string    query    **参数解释：**
    域名。
    搜索模式默认为模糊搜索。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --offset
    optional    integer    query    **参数解释：**
    分页查询起始偏移量，表示从偏移量的下一个资源开始查询。
    **约束限制：**
    当设置marker不为空时，以marker为分页起始标识，offset不生效。
    **取值范围：**
    0~2147483647。
    **默认取值：**
    0
  --router_id
    optional    string    query    **参数解释：**
    关联VPC的ID。
     **约束限制：**
    不涉及。            
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --search_mode
    optional    string    query    **参数解释：**
    查询条件搜索模式。
    **约束限制：**
    不涉及。
    **取值范围：**
    - like：模糊搜索
    - equal：精确搜索
    
    **默认取值：**
    不涉及。
  --sort_dir
    optional    string    query    **参数解释：**
    查询结果中域名列表的排序方式。
    **约束限制：**
    不涉及。
    **取值范围：**
    - desc：降序排序
    - asc：升序排序
    
    **默认取值：**
    desc
  --sort_key
    optional    string    query    **参数解释：**
    查询结果中域名列表的排序字段。
    **约束限制：**
    不涉及。
    **取值范围：**
    - name：域名
    - created_at：创建时间
    - updated_at：更新时间
    
    **默认取值：**
    created_at
  --status
    optional    string    query    **参数解释：**
    内网域名状态。
    **约束限制：**
    不涉及。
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
    
    **默认取值：**
    不涉及。
  --tags
    optional    string    query    **参数解释：**
    内网域名的标签，包括标签键和标签值。
    取值格式：key1,value1|key2,value2。
    **约束限制：**
    - 多个标签之间用“|”分开，每个标签的键值用英文逗号“,”相隔。
    - 多个标签之间为“与”的关系。
    - 搜索模式为精确搜索。如果资源标签值value是以&ast;开头时，则按照&ast;后面的值全模糊匹配。
    
    **取值范围：**
    最多可以查询20个标签。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud DNS ListPrivateZones --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DNS ListPrivateZones --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "enterprise_project_id": "value",
    "id": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "offset": 1,
    "router_id": "value",
    "search_mode": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "status": "value",
    "tags": "value",
    "type": "value"
  }
}
```

```bash
hcloud DNS ListPrivateZones --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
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
  metadata.total_count
    integer    **参数解释：**
    满足查询条件的资源总数，不受分页（即limit、offset参数）影响。
    **取值范围：**
    不涉及。
  zones.[N].id
    string    **参数解释：**
    域名的ID，UUID形式的一个资源标识。
    **取值范围：**
    不涉及。
  zones.[N].name
    string    **参数解释：**
    域名。
    **取值范围：**
    由多个以点分隔的字符串组成，可包含字母、数字、汉字、中划线，中划线不能在开头或末尾，单个字符串不超过63个字符，域名总长度不超过254个字符。
  zones.[N].description
    string    **参数解释：**
    域名的描述信息。
    **取值范围：**
    长度不超过255个字符。
  zones.[N].email
    string    **参数解释：**
    管理该域名的管理员邮箱，用于生成该域名的SOA记录。
    **取值范围：**
    不涉及。
  zones.[N].zone_type
    string    **参数解释：**
    域名类型。
    **取值范围：**
    private：内网域名。
  zones.[N].ttl
    integer    **参数解释：**
    该域名下SOA记录中的有效缓存时间，以秒为单位。
    **取值范围：**
    1~2147483647。
  zones.[N].serial
    integer    **参数解释：**
    该域名下SOA记录中用于标识域名文件变更的序列值，用于主从节点同步。
    **取值范围：**
    不涉及。
  zones.[N].status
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
  zones.[N].record_num
    integer    **参数解释：**
    该域名下的记录集个数。
    **取值范围：**
    不涉及。
  zones.[N].proxy_pattern
    string    **参数解释：**
    内网域名的子域名递归解析代理模式。
    **取值范围：**
    - AUTHORITY：当前域名未开启递归解析代理
    - RECURSIVE：当前域名已开启递归解析代理
  zones.[N].pool_id
    string    **参数解释：**
    托管该域名的pool，由系统分配。
    **取值范围：**
    不涉及。
  zones.[N].project_id
    string    **参数解释：**
    域名所属的项目ID。
    **取值范围：**
    不涉及。
  zones.[N].created_at
    string    **参数解释：**
    域名的创建时间。
    格式：yyyy-MM-dd'T'HH:mm:ss.SSS。
    **取值范围：**
    不涉及。
  zones.[N].updated_at
    string    **参数解释：**
    域名的最近一次修改时间。
    格式：yyyy-MM-dd'T'HH:mm:ss.SSS。
    **取值范围：**
    不涉及。
  zones.[N].links.self
    string    **参数解释：**
    当前页面的链接。
    **取值范围：**
    不涉及。
  zones.[N].links.next
    string    **参数解释：**
    下一页的链接。
    **取值范围：**
    不涉及。
  zones.[N].tags.[N].key
    string    **参数解释：**
    标签键。
    **取值范围：**
    - 不能为空。
    - 对于同一资源键的取值唯一。
    - 长度不超过128个字符。
    - 取值可以包含任意语种字母、数字、空格，以及_ . : = + - @特殊字符，但首尾不能含有空格，不能以_sys_开头。
  zones.[N].tags.[N].value
    string    **参数解释：**
    标签值。
    **取值范围：**
    - 可以为空。
    - 长度不超过255个字符。
    - 取值可以包含任意语种字母、数字、空格，以及_ . : / = + - @特殊字符。
  zones.[N].masters.[N]
    array<string>    **参数解释：**
    主从模式中，从DNS服务器获取DNS信息。
    **取值范围：**
    不涉及。
  zones.[N].routers.[N].status
    string    **参数解释：**
    关联VPC的状态。
    **取值范围：**
    不涉及。
  zones.[N].routers.[N].router_id
    string    **参数解释：**
    关联VPC的ID。
    **取值范围：**
    不涉及。
  zones.[N].routers.[N].router_region
    string    **参数解释：**
    关联VPC所在的region。
    **取值范围：**
    不涉及。
  zones.[N].enterprise_project_id
    string    **参数解释：**
    域名所属的企业项目ID。可以使用该字段过滤企业项目下的域名。
    **取值范围：**
    最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。“0”表示默认企业项目。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "links": {
    "next": "https://Endpoint/v2/zones?type=private\u0026limit=10\u0026marker=ff8080825b8fc86c015b94bc6f8712c3",
    "self": "https://Endpoint/v2/zones?type=private\u0026limit=10"
  },
  "metadata": {
    "total_count": 2
  },
  "zones": [
    {
      "created_at": "2017-04-22T08:17:08.997",
      "description": "This is an example zone.",
      "email": "xx@example.com",
      "enterprise_project_id": 0,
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
      "tags": [],
      "ttl": 300,
      "updated_at": "2017-04-22T08:17:09.997",
      "zone_type": "private"
    },
    {
      "created_at": "2017-04-22T08:17:08.997",
      "description": "This is an example zone.",
      "email": "xx@example.org",
      "enterprise_project_id": 0,
      "id": "ff8080825b95142f015b951f87280029",
      "links": {
        "self": "https://Endpoint/v2/zones/ff8080825b95142f015b951f87280029"
      },
      "masters": [],
      "name": "example.org.",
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
      "tags": [],
      "ttl": 300,
      "updated_at": "2017-04-22T08:17:09.997",
      "zone_type": "private"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
