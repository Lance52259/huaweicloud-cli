# ListAssociatedResourceRules

查询当前规则列表

- 云服务：TMS（TMS）
- 接口版本：v1
- 请求方式：`GET /v2/tms/associated-resources/rules`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    查询记录数。
  --marker
    optional    string    query    分页位置标识（索引）。从marker指定索引的下一条数据开始查询。
  --region_id
    optional    string    query    规则的区域ID
  --setting_name
    optional    string    query    规则的配置名称
```

## 请求示例

1. 执行 `hcloud TMS ListAssociatedResourceRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud TMS ListAssociatedResourceRules --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "marker": "value",
    "region_id": "value",
    "setting_name": "value"
  }
}
```

```bash
hcloud TMS ListAssociatedResourceRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  rules.[N].setting_name
    string    规则的配置名称
  rules.[N].tag_keys.[N]
    array<string>    规则作的用标签范围。如果为空则表示对全部标签生效。
  rules.[N].existing_resource_status
    string    特性开关，规则是否在存量资源生效。
  rules.[N].auto_delete_status
    string    特性开关，主资源与子资源关系解除后是否自动删除子资源中与主资源标签键一致的标签。
  rules.[N].status
    string    规则状态
  rules.[N].region_id
    string    规则生效的区域Id
  total_count
    integer    记录总数
  page_info.next_marker
    string    分页位置标识（索引）。从marker指定索引的下一条数据开始查询。
  page_info.current_count
    integer    当前页的数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 2,
    "next_marker": "rule:AttachVolume-DetachVolume-TagServer:Ecs-Cloudservers:Evs-Volumes"
  },
  "rules": [
    {
      "auto_delete_status": "enabled",
      "existing_resource_status": "enabled",
      "region_id": "cn-north-7",
      "setting_name": "rule:AttachVolume-DetachVolume-TagServer:Ecs-Cloudservers:Evs-Volumes",
      "status": "enabled",
      "tag_keys": [
        "key1",
        "key2"
      ]
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
