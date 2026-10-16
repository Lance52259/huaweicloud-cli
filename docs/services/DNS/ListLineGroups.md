# ListLineGroups

查询线路分组列表。该接口部分区域未上线，如需使用请提交工单申请开通。

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`GET /v2.1/linegroups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    分页查询时配置每页返回的资源个数。
    
    取值范围：0~500
    
    取值一般为10，20，50。默认值为500。
  --line_id
    optional    string    query    线路分组ID。
    模糊匹配。
  --name
    optional    string    query    线路分组名称。
    模糊匹配。
  --offset
    optional    integer    query    分页查询起始偏移量，表示从偏移量的下一个资源开始查询。
    
    取值范围：0~2147483647
    
    默认值为0。
    
    当设置marker不为空时，以marker为分页起始标识，offset不生效。
```

## 请求示例

1. 执行 `hcloud DNS ListLineGroups --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DNS ListLineGroups --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "line_id": "value",
    "name": "value",
    "offset": 1
  }
}
```

```bash
hcloud DNS ListLineGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  linegroups.[N].name
    string    线路分组名称。
  linegroups.[N].lines.[N]
    array<string>    线路分组包含的线路列表。
    解析线路ID。
  linegroups.[N].status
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
  linegroups.[N].description
    string    线路分组的描述信息
  linegroups.[N].line_id
    string    线路分组的ID。
  linegroups.[N].created_at
    string    创建时间。
    格式：yyyy-MM-dd'T'HH:mm:ss.SSS。
  linegroups.[N].updated_at
    string    更新时间。
    格式：yyyy-MM-dd'T'HH:mm:ss.SSS。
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
  "linegroups": [
    {
      "created_at": "2019-07-29T08:41:38.096",
      "description": "123",
      "line_id": "lgroup_ff8080826c33046a016c3ce46a3322cf",
      "lines": [
        "ST",
        "LA"
      ],
      "name": "linegroup",
      "status": "ACTIVE",
      "updated_at": "2019-07-29T08:41:38.610"
    },
    {
      "created_at": "2019-07-29T08:00:25.443",
      "description": "auto create",
      "line_id": "lgroup_4011afa26c33050b016c3cbeaf650f84",
      "lines": [
        "Liantong",
        "Dianxin_Guangdong"
      ],
      "name": "20190729034848812group",
      "status": "ACTIVE",
      "updated_at": "2019-07-29T08:00:26.040"
    }
  ],
  "metadata": {
    "total_count": 2
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
