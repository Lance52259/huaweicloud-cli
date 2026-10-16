# DeleteRecordSets

当您的记录集不再使用时，您可以通过调用此接口将其删除。

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`DELETE 02 /v2.1/zones/{{zone_id}}/recordsets/{{recordset_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --recordset_id
    required    string    path    **参数解释：**
    记录集ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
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
hcloud DNS DeleteRecordSets --cli-profile=profileName --recordset_id=value --zone_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  id
    string    **参数解释：**
    记录集的ID。
    **取值范围：**
    不涉及。
  name
    string    **参数解释：**
    记录集的名称。
    **取值范围：**
    不涉及。
  description
    string    **参数解释：**
    记录集的描述信息。
    **取值范围：**
    长度不超过255个字符。
  zone_id
    string    **参数解释：**
    托管该记录的域名ID。
    **取值范围：**
    不涉及。
  zone_name
    string    **参数解释：**
    托管该记录的域名。
    **取值范围：**
    不涉及。
  type
    string    **参数解释：**
    记录类型。
    **取值范围：**
    不涉及。
  ttl
    integer    **参数解释：**
    解析记录在本地DNS服务器的缓存时间，缓存时间越长更新生效越慢，以秒为单位。
    **取值范围：**
    不涉及。
  records.[N]
    array<string>    **参数解释：**
    域名解析后的值。
    **取值范围：**
    不涉及。
  created_at
    string    **参数解释：**
    记录集的创建时间。
    格式：yyyy-MM-dd'T'HH:mm:ss.SSS。
    **取值范围：**
    不涉及。
  updated_at
    string    **参数解释：**
    记录集的最近一次修改时间。
    格式：yyyy-MM-dd'T'HH:mm:ss.SSS。
    **取值范围：**
    不涉及。
  status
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
  default
    boolean    **参数解释：**
    标识是否由系统默认生成，系统默认生成的记录集不能删除。
    **取值范围：**
    不涉及。
  project_id
    string    **参数解释：**
    该记录集所属的项目ID。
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
  line
    string    **参数解释：**
    解析线路ID。
    **取值范围：**
    不涉及。
  weight
    integer    **参数解释：**
    解析记录的权重。
    **取值范围：**
    0~1000。
  health_check_id
    string    **参数解释：**
    健康检查ID。
    **取值范围：**
    不涉及。
  alias_target.resource_type
    string    **参数解释：**
    资源服务类型，支持别名记录的服务。
    **约束限制：**
    不涉及。
    **取值范围：**
    - cloudsite：企业门户
    - waf：Web应用防火墙
    
    **默认取值：**
    不涉及。
  alias_target.resource_domain_name
    string    **参数解释：**
    对应服务下的域名，由各服务提供。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "alias_target": null,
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
  "status": "PENDING_DELETE",
  "ttl": 300,
  "type": "A",
  "updated_at": "2016-11-17T12:56:06.439",
  "weight": 1,
  "zone_id": "2c9eb155587194ec01587224c9f90149",
  "zone_name": "example.com."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
