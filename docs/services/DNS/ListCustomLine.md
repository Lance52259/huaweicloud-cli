# ListCustomLine

查询自定义线路。

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`GET /v2.1/customlines`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --ip
    optional    string    query    IP地址范围。
  --limit
    optional    integer    query    分页查询时配置每页返回的资源个数。
    当查询详细信息时：取值范围：0~100取值一般为10，20，50默认为100。
    当查询概要信息时：取值范围：0~3000默认为3000。
  --line_id
    optional    string    query    解析线路ID。
  --name
    optional    string    query    解析线路名称。
  --offset
    optional    integer    query    分页查询起始偏移量，表示从偏移量的下一个资源开始查询。
    
    取值范围：0~2147483647
    
    默认值为0。
    
    当设置marker不为空时，以marker为分页起始标识，offset不生效。
  --show_detail
    optional    boolean    query    是否查询详细信息。
    
    取值范围：
    
    true：是，查询详细信息。
    false：否，不查询详细信息。
    默认为true。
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
    - ERROR：失败
    
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud DNS ListCustomLine --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DNS ListCustomLine --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "ip": "value",
    "limit": 1,
    "line_id": "value",
    "name": "value",
    "offset": 1,
    "show_detail": true,
    "status": "value"
  }
}
```

```bash
hcloud DNS ListCustomLine --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  lines.[N].line_id
    string    解析线路ID。
  lines.[N].name
    string    解析线路名称。
  lines.[N].ip_segments.[N]
    array<string>    IP地址段。
  lines.[N].created_at
    string    创建时间。
    格式：yyyy-MM-dd'T'HH:mm:ss.SSS。
  lines.[N].updated_at
    string    更新时间。
    格式：yyyy-MM-dd'T'HH:mm:ss.SSS。
  lines.[N].status
    string    **参数解释：**
    资源状态。
    **取值范围：**
    - ACTIVE：正常
    - PENDING_CREATE：创建中
    - PENDING_UPDATE：更新中
    - PENDING_DELETE：删除中
    - PENDING_FREEZE：冻结中
    - FREEZE：冻结
    - ERROR：失败
  lines.[N].description
    string    自定义线路的描述信息。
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
  "lines": [
    {
      "created_at": "2019-04-10T10:03:17.827",
      "description": "1234",
      "ip_segments": [
        "1.1.1.1-1.1.1.1",
        "1.1.1.2-1.1.1.3"
      ],
      "line_id": "custom_2ce45ef669fc87870169fcbada7a0007",
      "name": "customline",
      "status": "ACTIVE",
      "updated_at": "2019-04-10T10:03:57.207"
    }
  ],
  "metadata": {
    "total_count": 1
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
