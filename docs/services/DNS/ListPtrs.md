# ListPtrs

查询弹性公网IP的反向解析记录列表。

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`GET /v2.1/ptrs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --enterprise_project_id
    optional    string    query    反向解析关联的企业项目ID，长度不超过36个字符。
  --limit
    optional    integer    query    分页查询时配置每页返回的资源个数。
    取值范围：0~500
    取值一般为10，20，50。默认值为500。
  --marker
    optional    string    query    分页查询起始的资源ID，为空时为查询第一页。
    默认值为空。
  --offset
    optional    integer    query    分页查询起始偏移量，表示从偏移量的下一个资源开始查询。
    取值范围：0~2147483647
    默认值为0。
    当设置marker不为空时，以marker为分页起始标识，offset不生效。
  --resource_type
    optional    string    query    弹性公网IP类型。
    
    取值范围：
    publicip：弹性公网IP（EIP）
  --status
    optional    string    query    **参数解释：**
    资源状态。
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
    - ERROR：失败
    
    **默认取值：**
    不涉及。
  --tags
    optional    string    query    资源标签。
    取值格式：key1,value1|key2,value2
    多个标签之间用“|”分开，每个标签的键值用英文逗号“,”相隔。
```

## 请求示例

1. 执行 `hcloud DNS ListPtrs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DNS ListPtrs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "marker": "value",
    "offset": 1,
    "resource_type": "value",
    "status": "value",
    "tags": "value"
  }
}
```

```bash
hcloud DNS ListPtrs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  floatingips.[N].ptrdnames.[N]
    array<string>    反向解析记录对应的域名列表，最大个数不超过10个。
  floatingips.[N].id
    string    反向解析记录的ID。
  floatingips.[N].publicip.region
    string    弹性公网IP（EIP）所属的区域。
  floatingips.[N].publicip.id
    string    弹性公网IP（EIP）的ID。
  floatingips.[N].publicip.address
    string    弹性公网IP（EIP）。
  floatingips.[N].description
    string    对反向解析记录的描述。
  floatingips.[N].ttl
    integer    反向解析记录在本地DNS服务器的缓存时间，缓存时间越长更新生效越慢，以秒为单位。
  floatingips.[N].status
    string    **参数解释：**
    资源状态。
    **取值范围：**
    - ACTIVE：正常
    - PENDING_CREATE：创建中
    - PENDING_UPDATE：更新中
    - PENDING_DELETE：删除中
    - PENDING_FREEZE：冻结中
    - FREEZE：冻结
    - ILLEGAL：违规冻结
    - POLICE：公安冻结
    - ERROR：失败
  floatingips.[N].links.self
    string    **参数解释：**
    当前页面的链接。
    **取值范围：**
    不涉及。
  floatingips.[N].links.next
    string    **参数解释：**
    下一页的链接。
    **取值范围：**
    不涉及。
  floatingips.[N].enterprise_project_id
    string    反向解析关联的企业项目ID，长度不超过36个字符。
  floatingips.[N].tags.[N].key
    string    **参数解释：**
    标签键。
    **取值范围：**
    - 不能为空。
    - 对于同一资源键的取值唯一。
    - 长度不超过128个字符。
    - 取值可以包含任意语种字母、数字、空格，以及_ . : = + - @特殊字符，但首尾不能含有空格，不能以_sys_开头。
  floatingips.[N].tags.[N].value
    string    **参数解释：**
    标签值。
    **取值范围：**
    - 可以为空。
    - 长度不超过255个字符。
    - 取值可以包含任意语种字母、数字、空格，以及_ . : / = + - @特殊字符。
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
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "floatingips": [
    {
      "enterprise_project_id": 0,
      "id": "9a175b97889f2f3501889fa3a8a66ed0",
      "links": {
        "self": "https://Endpoint/v2.1/ptrs/9a175b97889f2f3501889fa3a8a66ed0"
      },
      "ptrdnames": [
        "www.example.com.",
        "mail.example.com."
      ],
      "publicip": {
        "address": "215.255.1.80",
        "id": "a1645603-9814-44f9-ba19-1c565af9eb81",
        "region": "xxx"
      },
      "status": "ACTIVE",
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        }
      ],
      "ttl": 300
    }
  ],
  "links": {
    "self": "https://Endpoint/v2.1/ptrs"
  },
  "metadata": {
    "total_count": 1
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
