# CreatePrivateZone

内网域名是指在VPC中生效的域名，内网域名创建后，用户可以将其与私网IP地址相关联，为云服务提供VPC内的内网域名解析服务。

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`POST 02 /v2/zones`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --name
    required    string    body    **参数解释：**
    域名。
    **约束限制：**
    不涉及。
    **取值范围：**
    由多个以点分隔的字符串组成，可包含字母、数字、汉字、中划线，中划线不能在开头或末尾，单个字符串不超过63个字符，域名总长度不超过254个字符。
    **默认取值：**
    不涉及。
  --router.router_id
    required    string    body    关联VPC的ID。
  --zone_type
    required    string    body    **参数解释：**
    域名类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    private：内网域名。
    **默认取值：**
    不涉及。
  --description
    optional    string    body    **参数解释：**
    域名的描述信息。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度不超过255个字符。
    **默认取值：**
    不涉及。
  --email
    optional    string    body    **参数解释：**
    管理该域名的管理员邮箱，用于生成该域名的SOA记录。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --enterprise_project_id
    optional    string    body    **参数解释：**
    域名所属的企业项目ID。可以使用该字段过滤企业项目下的域名。
    **约束限制：**
    不涉及。
    **取值范围：**
    最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。“0”表示默认企业项目。
    **默认取值：**
    0
  --proxy_pattern
    optional    string    body    **参数解释：**
    内网域名的子域名递归解析代理模式。
    **约束限制：**
    不涉及。
    **取值范围：**
    - AUTHORITY：当前域名未开启递归解析代理
    - RECURSIVE：当前域名已开启递归解析代理
    
    **默认取值：**
    AUTHORITY。
  --router.router_region
    optional    string    body    关联VPC所在的region。
  --router.status
    optional    string    body    **参数解释：**
    资源状态。
    **取值范围：**
    - ACTIVE：正常
    - PENDING_CREATE：创建中
    - PENDING_DELETE：删除中
    - ERROR：失败
  --tags.[N].key
    optional    string    body    **参数解释：**
    标签键。
    **取值范围：**
    - 不能为空。
    - 对于同一资源键的取值唯一。
    - 长度不超过128个字符。
    - 取值可以包含任意语种字母、数字、空格，以及_ . : = + - @特殊字符，但首尾不能含有空格，不能以_sys_开头。
  --tags.[N].value
    optional    string    body    **参数解释：**
    标签值。
    **取值范围：**
    - 可以为空。
    - 长度不超过255个字符。
    - 取值可以包含任意语种字母、数字、空格，以及_ . : / = + - @特殊字符。
  --ttl
    optional    integer    body    **参数解释：**
    用于填写默认生成的SOA记录中有效缓存时间，以秒为单位。
    **约束限制：**
    不涉及。
    **取值范围：**
    1~2147483647。
    **默认取值：**
    300
```

## 请求示例

1. 执行 `hcloud DNS CreatePrivateZone --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DNS CreatePrivateZone --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "email": "value",
    "enterprise_project_id": "value",
    "name": "value",
    "proxy_pattern": "value",
    "router": {
      "router_id": "value",
      "router_region": "value",
      "status": "value"
    },
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "ttl": 1,
    "zone_type": "value"
  }
}
```

```bash
hcloud DNS CreatePrivateZone --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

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
    该参数暂未使用。
    **取值范围：**
    不涉及。
  status
    string    **参数解释：**
    内网域名状态。
    **取值范围：**
    - ACTIVE：正常
    - PENDING_CREATE：创建中
    - DISABLE：暂停
  record_num
    integer    **参数解释：**
    该域名下的记录集个数。
    **取值范围：**
    不涉及。
  proxy_pattern
    string    **参数解释：**
    内网域名的子域名递归解析代理模式。
    **取值范围：**
    - AUTHORITY：当前域名未开启递归解析代理
    - RECURSIVE：当前域名已开启递归解析代理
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
  router.status
    string    **参数解释：**
    关联VPC的状态。
    **取值范围：**
    不涉及。
  router.router_id
    string    **参数解释：**
    关联VPC的ID。
    **取值范围：**
    不涉及。
  router.router_region
    string    **参数解释：**
    关联VPC所在的region。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "created_at": "2017-04-22T08:17:08.997",
  "description": "This is an example zone.",
  "email": "xx@example.com",
  "id": "ff8080825b8fc86c015b94bc6f8712c3",
  "links": {
    "self": "https://Endpoint/v2/zones/ff8080825b8fc86c015b94bc6f8712c3"
  },
  "masters": [],
  "name": "example.com.",
  "pool_id": "ff8080825ab738f4015ab7513298010e",
  "project_id": "e55c6f3dc4e34c9f86353b664ae0e70c",
  "proxy_pattern": "AUTHORITY",
  "record_num": 0,
  "router": {
    "router_id": "19664294-0bf6-4271-ad3a-94b8c79c6558",
    "router_region": "xx",
    "status": "PENDING_CREATE"
  },
  "serial": 1,
  "status": "PENDING_CREATE",
  "ttl": 300,
  "updated_at": null,
  "zone_type": "private"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
