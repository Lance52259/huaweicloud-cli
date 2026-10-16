# ListRecordSetsWithLine

当您的记录集创建成功后，您可以通过调用此接口查询所有记录集信息，包括名称、ID、状态、所属域名、解析记录值、标签、TTL、创建时间、修改时间、描述等。

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`GET /v2.1/recordsets`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --health_check_id
    optional    string    query    **参数解释：**
    健康检查ID。
    搜索模式默认为模糊搜索。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --id
    optional    string    query    **参数解释：**
    待查询的记录集ID。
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
  --line_id
    optional    string    query    **参数解释：**
    解析线路ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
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
    待查询的记录集的域名中包含此name。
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
  --records
    optional    string    query    **参数解释：**
    待查询的记录集的值。
    搜索模式默认为模糊搜索。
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
    name默认模糊搜索，其他默认精确搜索。
  --sort_dir
    optional    string    query    **参数解释：**
    查询结果中记录集列表的排序方式。
    **约束限制：**
    不涉及。
    **取值范围：**
    - desc：降序排序
    - asc：升序排序
    
    **默认取值：**
    desc
  --sort_key
    optional    string    query    **参数解释：**
    查询结果中记录集列表的排序字段。
    **约束限制：**
    不涉及。
    **取值范围：**
    - name：记录集名称
    - type：记录集类型
    - created_at：创建时间
    - updated_at：更新时间
    
    **默认取值：**
    created_at
  --status
    optional    string    query    **参数解释：**
    记录集状态。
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
    记录集的标签，包括标签键和标签值。
    取值格式：key1,value1|key2,value2。
    **约束限制：**
    - 多个标签之间用“|”分开，每个标签的键值用英文逗号“,”相隔。
    - 多个标签之间为“与”的关系。
    - 搜索模式为精确搜索。如果资源标签值value是以&ast;开头时，则按照&ast;后面的值全模糊匹配。
    
    **取值范围：**
    最多可以查询20个标签。
    **默认取值：**
    不涉及。
  --type
    optional    string    query    **参数解释：**
    记录集的类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - A：将域名解析到指定的IPv4地址。
    - AAAA：将域名解析到指定的IPv6地址。
    - MX：指定域名对应的邮件服务器。
    - CNAME：将域名解析到另一域名，或者多个域名映射到同一域名上。
    - TXT：用于对域名进行标识和说明。
    - SRV：用于记录某台服务器对外提供了哪些服务。
    - NS：指定域名的权威DNS服务器。
    - SOA：提供域名的基本信息和权威服务器的详细信息。
    - CAA：指定为域名颁发HTTPS证书的授权CA机构，仅支持公网域名解析。
    - PTR：指定IP地址反向解析记录，仅支持内网域名解析。
    
    **默认取值：**
    不涉及。
  --zone_id
    optional    string    query    **参数解释：**
    域名的ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --zone_type
    optional    string    query    **参数解释：**
    记录集所属域名的类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - public：表示查询公网域名的记录集。
    - private：表示查询内网域名的记录集。
    
    **默认取值：**
    public。
```

## 请求示例

1. 执行 `hcloud DNS ListRecordSetsWithLine --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DNS ListRecordSetsWithLine --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "health_check_id": "value",
    "id": "value",
    "limit": 1,
    "line_id": "value",
    "marker": "value",
    "name": "value",
    "offset": 1,
    "records": "value",
    "search_mode": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "status": "value",
    "tags": "value",
    "type": "value",
    "zone_id": "value",
    "zone_type": "value"
  }
}
```

```bash
hcloud DNS ListRecordSetsWithLine --cli-profile=profileName --cli-jsonInput=request.json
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
  recordsets.[N].id
    string    **参数解释：**
    记录集的ID。
    **取值范围：**
    不涉及。
  recordsets.[N].name
    string    **参数解释：**
    记录集的名称。
    **取值范围：**
    不涉及。
  recordsets.[N].description
    string    **参数解释：**
    记录集的描述信息。
    **取值范围：**
    长度不超过255个字符。
  recordsets.[N].zone_id
    string    **参数解释：**
    托管该记录的域名ID。
    **取值范围：**
    不涉及。
  recordsets.[N].zone_name
    string    **参数解释：**
    托管该记录的域名。
    **取值范围：**
    不涉及。
  recordsets.[N].type
    string    **参数解释：**
    记录类型。
    **取值范围：**
    - A：将域名解析到指定的IPv4地址。
    - AAAA：将域名解析到指定的IPv6地址。
    - MX：指定域名对应的邮件服务器。
    - CNAME：将域名解析到另一域名，或者多个域名映射到同一域名上。
    - TXT：用于对域名进行标识和说明。
    - SRV：用于记录某台服务器对外提供了哪些服务。
    - NS：指定域名的权威DNS服务器。
    - SOA：提供域名的基本信息和权威服务器的详细信息。
    - CAA：指定为域名颁发HTTPS证书的授权CA机构，仅支持公网域名解析。
    - PTR：指定IP地址反向解析记录，仅支持内网域名解析。
  recordsets.[N].ttl
    integer    **参数解释：**
    解析记录在本地DNS服务器的缓存时间，缓存时间越长更新生效越慢，以秒为单位。
    **取值范围：**
    1~2147483647。
  recordsets.[N].records.[N]
    array<string>    **参数解释：**
    域名解析后的值。
    **取值范围：**
    不涉及。
  recordsets.[N].created_at
    string    **参数解释：**
    记录集的创建时间。
    格式：yyyy-MM-dd'T'HH:mm:ss.SSS。
    **取值范围：**
    不涉及。
  recordsets.[N].updated_at
    string    **参数解释：**
    记录集的最近一次修改时间。
    格式：yyyy-MM-dd'T'HH:mm:ss.SSS。
    **取值范围：**
    不涉及。
  recordsets.[N].status
    string    **参数解释：**
    记录集状态。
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
  recordsets.[N].default
    boolean    **参数解释：**
    标识是否由系统默认生成，系统默认生成的记录集不能删除。
    **取值范围：**
    不涉及。
  recordsets.[N].project_id
    string    **参数解释：**
    该记录集所属的项目ID。
    **取值范围：**
    不涉及。
  recordsets.[N].links.self
    string    **参数解释：**
    当前页面的链接。
    **取值范围：**
    不涉及。
  recordsets.[N].links.next
    string    **参数解释：**
    下一页的链接。
    **取值范围：**
    不涉及。
  recordsets.[N].tags.[N].key
    string    **参数解释：**
    标签键。
    **取值范围：**
    - 不能为空。
    - 对于同一资源键的取值唯一。
    - 长度不超过128个字符。
    - 取值可以包含任意语种字母、数字、空格，以及_ . : = + - @特殊字符，但首尾不能含有空格，不能以_sys_开头。
  recordsets.[N].tags.[N].value
    string    **参数解释：**
    标签值。
    **取值范围：**
    - 可以为空。
    - 长度不超过255个字符。
    - 取值可以包含任意语种字母、数字、空格，以及_ . : / = + - @特殊字符。
  recordsets.[N].line
    string    **参数解释：**
    解析线路ID。
    **取值范围：**
    不涉及。
  recordsets.[N].line_name
    string    **参数解释：**
    解析线路名称。
    **取值范围：**
    不涉及。
  recordsets.[N].weight
    integer    **参数解释：**
    解析记录的权重。
    **取值范围：**
    0~1000。
  recordsets.[N].health_check_id
    string    **参数解释：**
    健康检查ID。
    **取值范围：**
    不涉及。
  recordsets.[N].alias_target.resource_type
    string    **参数解释：**
    资源服务类型，支持别名记录的服务。
    **约束限制：**
    不涉及。
    **取值范围：**
    - cloudsite：企业门户
    - waf：Web应用防火墙
    
    **默认取值：**
    不涉及。
  recordsets.[N].alias_target.resource_domain_name
    string    **参数解释：**
    对应服务下的域名，由各服务提供。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  metadata.total_count
    integer    **参数解释：**
    满足查询条件的资源总数，不受分页（即limit、offset参数）影响。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "links": {
    "next": "https://Endpoint/v2.1/recordsets?limit=10\u0026marker=2c9eb155587194ec01587224c9f9014a",
    "self": "https://Endpoint/v2.1/recordsets"
  },
  "metadata": {
    "total_count": 5
  },
  "recordsets": [
    {
      "alias_target": null,
      "created_at": "2016-11-17T11:56:03.439",
      "default": true,
      "health_check_id": null,
      "id": "2c9eb155587194ec01587224c9f9014a",
      "line": "default_view",
      "links": {
        "self": "https://Endpoint/v2.1/zones/2c9eb155587194ec01587224c9f90149/recordsets/2c9eb155587194ec01587224c9f9014a"
      },
      "name": "example.com.",
      "project_id": "e55c6f3dc4e34c9f86353b664ae0e70c",
      "records": [
        "ns1.hotrot.de. xx.example.com. (1 7200 900 1209600 300)"
      ],
      "status": "ACTIVE",
      "ttl": 300,
      "type": "SOA",
      "updated_at": "2016-11-17T11:56:06.439",
      "weight": 1,
      "zone_id": "2c9eb155587194ec01587224c9f90149",
      "zone_name": "example.com."
    },
    {
      "alias_target": null,
      "created_at": "2016-11-17T11:56:03.439",
      "default": true,
      "health_check_id": null,
      "id": "2c9eb155587194ec01587224c9f9014c",
      "line": "default_view",
      "links": {
        "self": "https://Endpoint/v2.1/zones/2c9eb155587194ec01587224c9f90149/recordsets/2c9eb155587194ec01587224c9f9014c"
      },
      "name": "example.com.",
      "project_id": "e55c6f3dc4e34c9f86353b664ae0e70c",
      "records": [
        "ns2.hotrot.de.",
        "ns1.hotrot.de."
      ],
      "status": "ACTIVE",
      "ttl": 172800,
      "type": "NS",
      "updated_at": "2016-11-17T11:56:06.439",
      "weight": 1,
      "zone_id": "2c9eb155587194ec01587224c9f90149",
      "zone_name": "example.com."
    },
    {
      "alias_target": null,
      "created_at": "2016-11-17T12:01:17.996",
      "default": true,
      "health_check_id": null,
      "id": "2c9eb155587228570158722996ca0002",
      "line": "xxx",
      "links": {
        "self": "https://Endpoint/v2.1/zones/2c9eb155587228570158722996c50001/recordsets/2c9eb155587228570158722996ca0002"
      },
      "name": "example.org.",
      "project_id": "e55c6f3dc4e34c9f86353b664ae0e70c",
      "records": [
        "ns1.hotrot.de. xx.example.org. (1 7200 900 1209600 300)"
      ],
      "status": "ACTIVE",
      "ttl": 300,
      "type": "SOA",
      "updated_at": "2016-11-17T12:56:06.439",
      "weight": 1,
      "zone_id": "2c9eb155587228570158722996c50001",
      "zone_name": "example.org."
    },
    {
      "alias_target": null,
      "created_at": "2016-11-17T12:01:17.996",
      "default": false,
      "health_check_id": null,
      "id": "2c9eb155587228570158722996ca0004",
      "line": "xxx",
      "links": {
        "self": "https://Endpoint/v2.1/zones/2c9eb155587228570158722996c50001/recordsets/2c9eb155587228570158722996ca0004"
      },
      "name": "example.org.",
      "project_id": "e55c6f3dc4e34c9f86353b664ae0e70c",
      "records": [
        "ns2.hotrot.de.",
        "ns1.hotrot.de."
      ],
      "status": "ACTIVE",
      "ttl": 172800,
      "type": "NS",
      "updated_at": "2016-11-17T12:56:06.439",
      "weight": 1,
      "zone_id": "2c9eb155587228570158722996c50001",
      "zone_name": "example.org."
    },
    {
      "alias_target": {
        "resource_domain_name": "2018122216193840mjysxoqn.cname.ysjianzhan.cn.",
        "resource_type": "cloudsite"
      },
      "created_at": "2016-11-17T12:03:17.827",
      "default": false,
      "description": "This is an example record set.",
      "health_check_id": null,
      "id": "2c9eb155587228570158722b6ac30007",
      "line": "default_view",
      "links": {
        "self": "https://Endpoint/v2.1/zones/2c9eb155587194ec01587224c9f90149/recordsets/2c9eb155587228570158722b6ac30007"
      },
      "name": "www.example.com.",
      "project_id": "e55c6f3dc4e34c9f86353b664ae0e70c",
      "records": [
        "abc.bcd.com."
      ],
      "status": "ACTIVE",
      "ttl": 300,
      "type": "A",
      "updated_at": "2016-11-17T12:56:06.439",
      "weight": 1,
      "zone_id": "2c9eb155587194ec01587224c9f90149",
      "zone_name": "example.com."
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
