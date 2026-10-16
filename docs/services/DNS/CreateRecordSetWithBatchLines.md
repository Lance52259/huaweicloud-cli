# CreateRecordSetWithBatchLines

批量线路创建记录集。属于原子性操作，如果存在一个参数校验不通过，则创建失败。仅公网域名支持。

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`POST /v2.1/zones/{{zone_id}}/recordsets/batch/lines`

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
  --lines.[N].line
    required    string    body    **参数解释：**
    解析线路ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --lines.[N].records.[N]
    required    array<string>    body    **参数解释：**
    解析记录的值。不同类型解析记录对应的值的规则不同。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --name
    required    string    body    **参数解释：**
    域名，后缀需以zone name结束且为FQDN（Fully Qualified Domain Name，全称域名），即以“.”结束的完整主机名。
    如“www.example.com.”。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --type
    required    string    body    **参数解释：**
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
    
    **默认取值：**
    不涉及。
  --description
    optional    string    body    **参数解释：**
    记录集的描述信息。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度不超过255个字符。
    **默认取值：**
    不涉及。
  --lines.[N].ttl
    optional    integer    body    **参数解释：**
    记录集的有效缓存时间，以秒为单位。
    **约束限制：**
    不涉及。
    **取值范围：**
    1~2147483647。
    **默认取值：**
    300
  --lines.[N].weight
    optional    integer    body    **参数解释：**
    解析记录的权重。
    **约束限制：**
    在相同域名、类型、线路下的解析记录，规则如下：
    - 全部设置权重，或全部不设置权重。
    - 当不设置权重时，只能创建一个解析记录。
    - 当设置权重时，最多能创建20个解析记录。
    
    **取值范围：**
    0~1000。
    - 当weight=null时，表示该解析记录不设置权重。
    - 当weight=0，表示备用域名解析记录。
    - 当weight>0，表示主用域名解析记录。
    
    **默认取值：**
    1。
```

## 请求示例

1. 执行 `hcloud DNS CreateRecordSetWithBatchLines --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DNS CreateRecordSetWithBatchLines --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "lines": [
      {
        "line": "value",
        "records": [
          {}
        ],
        "ttl": 1,
        "weight": 1
      }
    ],
    "name": "value",
    "type": "value"
  },
  "path": {
    "zone_id": "value"
  }
}
```

```bash
hcloud DNS CreateRecordSetWithBatchLines --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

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
  recordsets.[N].line
    string    **参数解释：**
    解析线路ID。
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
  recordsets.[N].bundle
    string    **参数解释：**
    规格，默认规格，保留字段。
    **取值范围：**
    不涉及。
  metadata.total_count
    integer    **参数解释：**
    满足查询条件的资源总数，不受分页（即limit、offset参数）影响。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "links": {
    "self": "https://Endpoint/v2.1/zones/2c9eb155587194ec01587224c9f90149/recordsets/batch/lines"
  },
  "metadata": {
    "total_count": 2
  },
  "recordsets": [
    {
      "created_at": "2016-11-17T12:03:17.827",
      "default": false,
      "description": "This is an example record set.",
      "health_check_id": "e55c6f3dc4e34c8e86353b664ae0e89f",
      "id": "2c9eb155587228570158722b6ac30007",
      "line": "default_view",
      "links": {
        "self": "https://Endpoint/v2.1/zones/2c9eb155587194ec01587224c9f90149/recordsets/2c9eb155587228570158722b6ac30007"
      },
      "name": "www.example.com.",
      "project_id": "e55c6f3dc4e34c9f86353b664ae0e70c",
      "records": [
        "192.168.10.2",
        "192.168.10.1"
      ],
      "status": "PENDING_CREATE",
      "ttl": 300,
      "type": "A",
      "updated_at": null,
      "weight": 0,
      "zone_id": "2c9eb155587194ec01587224c9f90149",
      "zone_name": "example.com."
    },
    {
      "created_at": "2016-11-17T12:03:17.827",
      "default": false,
      "description": "This is an example record set.",
      "health_check_id": "e55c6f3dc4e34c8e86353b664ae0e89c",
      "id": "2c9eb155587228570158722b6ac30008",
      "line": "Abroad",
      "links": {
        "self": "https://Endpoint/v2.1/zones/2c9eb155587194ec01587224c9f90149/recordsets/2c9eb155587228570158722b6ac30008"
      },
      "name": "www.example.com.",
      "project_id": "e55c6f3dc4e34c9f86353b664ae0e70c",
      "records": [
        "192.168.10.2",
        "192.168.10.1"
      ],
      "status": "PENDING_CREATE",
      "ttl": 300,
      "type": "A",
      "updated_at": null,
      "weight": 0,
      "zone_id": "2c9eb155587194ec01587224c9f90149",
      "zone_name": "example.com."
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
