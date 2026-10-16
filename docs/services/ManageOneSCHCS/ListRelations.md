# ListRelations

查询资源关系列表

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/access-cfg/v3.1/resource/relations`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --class_name
    optional    string    query    资源模型名称
  --limit
    optional    integer    query    指定返回的记录数，默认返回500条记录
  --start
    optional    integer    query    分页查询的起始位置，默认从0开始
```

## 请求示例

```bash
hcloud ManageOneSCHCS ListRelations --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "relations": [
    {
      "cardinality": 4,
      "id": "d3ace8a1-1b0f-4bc1-bef1-20b775920c69",
      "name": "string",
      "source_attr_name": "server_id",
      "source_class_name": "CLOUD_ECS_INSTANCE",
      "source_remark": "string",
      "source_service_id": "ecs",
      "target_attr_name": "id",
      "target_class_name": "CLOUD_EVS_INSTANCE",
      "target_remark": "string",
      "target_service_id": "evs"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
