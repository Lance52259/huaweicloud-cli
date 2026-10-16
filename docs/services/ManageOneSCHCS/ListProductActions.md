# ListProductActions

查询产品操作列表。


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/product/v3.0/support-actions`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    required    integer    query    页数。范围1~999
  --start
    required    integer    query    页码。范围1~999999
  --action
    optional    string    query    产品操作。
  --region_id
    optional    string    query    Region ID。
  --service_type
    optional    string    query    服务类型。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListProductActions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListProductActions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "action": "value",
    "limit": 1,
    "region_id": "value",
    "service_type": "value",
    "start": 1
  }
}
```

```bash
hcloud ManageOneSCHCS ListProductActions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "actions": [
    {
      "action": "apply",
      "action_name": "{\"en_US\":\"apply\",\"zh_CN\":\"apply\"}",
      "region_id": "cn-gloable-1",
      "service_type": "ecs"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
