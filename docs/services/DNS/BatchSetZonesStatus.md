# BatchSetZonesStatus

批量设置域名状态。
响应结果中只包含本次实际更新的域名。
支持公网域名、内网域名。

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`PUT /v2.1/zones/statuses`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --status
    required    string    body    **参数解释：**
    待设置域名状态。
    **约束限制：**
    不涉及。
    **取值范围：**
    - DISABLE：暂停解析
    - ENABLE：启用解析
    
    **默认取值：**
    不涉及。
  --zone_ids.[N]
    required    array<string>    body    **参数解释：**
    待设置域名ID列表。
    **约束限制：**
    最多支持50个。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud DNS BatchSetZonesStatus --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DNS BatchSetZonesStatus --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "status": "value",
    "zone_ids": [
      {}
    ]
  }
}
```

```bash
hcloud DNS BatchSetZonesStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  links.self
    string    当前资源的链接。
  zones.[N].id
    string    **参数解释：**
    域名的ID，UUID形式的一个资源标识。
    **取值范围：**
    不涉及。
  zones.[N].name
    string    **参数解释：**
    域名。
    **取值范围：**
    不涉及。
  zones.[N].description
    string    **参数解释：**
    对域名的描述信息。
    **取值范围：**
    长度不超过255个字符。
  zones.[N].email
    string    **参数解释：**
    管理该域名的管理员邮箱，用于生成该域名的SOA记录。
    **取值范围：**
    不涉及。
  zones.[N].ttl
    integer    **参数解释：**
    该域名下SOA记录中的有效缓存时间，以秒为单位。
    **取值范围：**
    1~2147483647。
  zones.[N].serial
    integer    **参数解释：**
    该域名下SOA记录中用于标识域名文件变更的序列值，用于主从节点同步。
    该参数暂未使用。
    **取值范围：**
    不涉及。
  zones.[N].masters.[N]
    array<string>    **参数解释：**
    主从模式中，从DNS服务器获取DNS信息。
    目前暂未使用。
    **取值范围：**
    不涉及。
  zones.[N].status
    string    **参数解释：**
    域名状态。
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
  zones.[N].zone_type
    string    **参数解释：**
    域名类型。
    **取值范围：**
    - public：公网域名
    - private：内网域名
  zones.[N].created_at
    string    **参数解释：**
    创建时间。
    格式：yyyy-MM-dd'T'HH:mm:ss.SSS。
    **取值范围：**
    不涉及。
  zones.[N].updated_at
    string    **参数解释：**
    更新时间。
    格式：yyyy-MM-dd'T'HH:mm:ss.SSS。
    **取值范围：**
    不涉及。
  zones.[N].record_num
    integer    **参数解释：**
    该域名下的记录集个数。
    **取值范围：**
    不涉及。
  zones.[N].links.self
    string    当前资源的链接。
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
    "self": "https://Endpoint/v2.1/zones/statuses"
  },
  "metadata": {
    "total_count": 2
  },
  "zones": [
    {
      "created_at": "2016-11-17T11:56:03.439",
      "description": "This is an example zone.",
      "email": "xx@example.com",
      "id": "2c9eb155587194ec01587224c9f90149",
      "links": {
        "self": "https://Endpoint/v2/zones/2c9eb155587194ec01587224c9f90149"
      },
      "masters": [],
      "name": "example.com.",
      "pool_id": "00000000570e54ee01570e9939b20019",
      "project_id": "e55c6f3dc4e34c9f86353b664ae0e70c",
      "record_num": 2,
      "serial": 0,
      "status": "DISABLE",
      "ttl": 300,
      "updated_at": "2016-11-17T11:56:05.528",
      "zone_type": "public"
    },
    {
      "created_at": "2016-11-17T12:01:17.996",
      "description": "This is an example zone.",
      "email": "xx@example.org",
      "id": "2c9eb155587228570158722996c50001",
      "links": {
        "self": "https://Endpoint/v2/zones/2c9eb155587228570158722996c50001"
      },
      "masters": [],
      "name": "example.org.",
      "pool_id": "00000000570e54ee01570e9939b20019",
      "project_id": "e55c6f3dc4e34c9f86353b664ae0e70c",
      "record_num": 2,
      "serial": 0,
      "status": "DISABLE",
      "ttl": 300,
      "updated_at": "2016-11-17T12:01:18.528",
      "zone_type": "public"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
