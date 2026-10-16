# ListRecordSets

查询域名解析记录集列表

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`GET /v1/traffic/recordsets`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud UCS ListRecordSets --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  links.self
    string    object信息
  links.next
    string    Next信息
  recordsets.[N].id
    string    记录集id
  recordsets.[N].description
    string    描述信息
  recordsets.[N].zone_id
    string    可用区id
  recordsets.[N].zone_name
    string    可用区名称
  recordsets.[N].type
    string    记录类型
  recordsets.[N].project_id
    string    项目id
  recordsets.[N].name
    string    记录集名称
  recordsets.[N].ttl
    integer    生存时间
  recordsets.[N].records.[N]
    array<string>    记录信息
  recordsets.[N].weight
    integer    比例
  recordsets.[N].line
    string    解析线路ID
  recordsets.[N].create_at
    string    创建时间
  recordsets.[N].update_at
    string    更新时间
  recordsets.[N].default
    boolean    是否为默认记录集合
  metadata.total_count
    integer    包含的记录集的个数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "links": {
    "next": "",
    "self": "https://dns.cn-north-5.myhuaweicloud.com/v2.1/recordsets"
  },
  "metadata": {
    "total_count": 5
  },
  "recordsets": [
    {
      "create_at": "",
      "default": false,
      "description": "",
      "id": "ff80808293ee8d6b01940ceb75492ddc",
      "name": "wokao.abcdef.com.",
      "project_id": "05495693df80d3c92fa1c01795c2be02",
      "records": [
        "100.85.216.156"
      ],
      "ttl": 300,
      "type": "A",
      "update_at": "",
      "weight": 1,
      "zone_id": "ff8080828f71b6ee018f93f9dbb818cf",
      "zone_name": "abcdef.com."
    },
    {
      "create_at": "",
      "default": false,
      "description": "",
      "id": "8abf68938cd86d00018d1d2acb184c23",
      "line": "default_view",
      "name": "gfsdf.xxx42352353442.xxx434234234.com.",
      "project_id": "05495693df80d3c92fa1c01795c2be02",
      "records": [
        "100.85.115.242"
      ],
      "ttl": 300,
      "type": "A",
      "update_at": "",
      "weight": 1,
      "zone_id": "8abf68938c33f127018c37c25cc71f08",
      "zone_name": "xxx42352353442.xxx434234234.com."
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
