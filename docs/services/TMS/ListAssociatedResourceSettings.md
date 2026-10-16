# ListAssociatedResourceSettings

查询当前规则的配置列表

- 云服务：TMS（TMS）
- 接口版本：v1
- 请求方式：`GET /v2/tms/associated-resources/settings`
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
```

## 请求示例

```bash
hcloud TMS ListAssociatedResourceSettings --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  settings.[N].setting_name
    string    规则的配置名称
  settings.[N].master_service
    string    主资源
  settings.[N].master_resource_type
    string    主资源类型
  settings.[N].associated_service
    string    关联资源
  settings.[N].associated_resource_type
    string    关联资源类型
  settings.[N].support_existing_resource
    boolean    是否规则是对存量资源生效。
  settings.[N].support_auto_delete
    boolean    是否支持关系解除后自动删除标签。
  settings.[N].region_ids.[N]
    array<string>    规则配置支持的区域Id。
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
    "current_count": 1,
    "next_marker": "rule:AttachVolume-DetachVolume-TagServer:Ecs-Cloudservers:Evs-Volumes"
  },
  "settings": [
    {
      "associated_resource_type": "volumes",
      "associated_service": "evs",
      "master_resource_type": "cloudservers",
      "master_service": "ecs",
      "region_ids": [
        "cn-north-7"
      ],
      "setting_name": "rule:AttachVolume-DetachVolume-TagServer:Ecs-Cloudservers:Evs-Volumes",
      "support_auto_delete": true,
      "support_existing_resource": true
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
