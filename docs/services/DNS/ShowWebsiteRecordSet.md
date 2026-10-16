# ShowWebsiteRecordSet

查询公网域名的网站域名。

**[公网域名为全局资源，请选择“华北-北京四（cn-north-4）”区域调用。](tag:hws)**
**[公网域名为全局资源，请选择“亚太-新加坡（ap-southeast-3）”区域调用。](tag:hws_hk)**

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`GET /v2.1/zones/{{zone_id}}/website-recordsets`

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
  --limit
    optional    integer    query    **参数解释：**
    分页查询时配置每页返回的资源个数。
    **约束限制：**
    不涉及。
    **取值范围：**
    0~500。
    **默认取值：**
    500
  --offset
    optional    integer    query    **参数解释：**
    分页查询起始偏移量，表示从偏移量的下一个资源开始查询。
    **约束限制：**
    当设置marker不为空时，以marker为分页起始标识，offset不生效。
    **取值范围：**
    0~2147483647。
    **默认取值：**
    0
```

## 请求示例

```bash
hcloud DNS ShowWebsiteRecordSet --cli-profile=profileName --zone_id=value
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
  recordsets.[N].create_at
    string    **参数解释：**
    记录集的创建时间。
    格式：yyyy-MM-dd'T'HH:mm:ss.SSS。
    **取值范围：**
    不涉及。
  recordsets.[N].update_at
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
    "self": "https://Endpoint/v2.1/zones/2c9eb155587194ec01587224c9f90149/website-recordsets?limit=10\u0026offset=0"
  },
  "metadata": {
    "total_count": 3
  },
  "recordsets": [
    {
      "name": "example.com."
    },
    {
      "name": "www.example.com."
    },
    {
      "name": "test.example.com."
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
