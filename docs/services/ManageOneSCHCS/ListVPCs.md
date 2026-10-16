# ListVPCs

查询租户侧指定项目下的VPC列表。


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/orchestration/v3.0/fcvpc/vpcs`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言信息。
  --cloud_infra_id
    required    string    query    云资源池ID。
  --id
    optional    string    query    根据ID名称搜索。支持模糊搜索。
  --limit
    optional    string    query    每页显示的条目数量，必须是非负整型数。
  --name
    optional    string    query    根据VPC名称搜索。支持模糊搜索。
  --start
    optional    string    query    分页查询的起始位置，必须是非负整型数。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListVPCs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListVPCs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "cloud_infra_id": "value",
    "id": "value",
    "limit": "value",
    "name": "value",
    "start": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListVPCs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total": 1,
  "vpcs": [
    {
      "create_time": "2019-01-31 09:44:58",
      "description": null,
      "name": "vpc_f128",
      "project_id": "64b1a319210c4b2f9cd3295e8ae9fe3a",
      "region_id": "cn-global-2",
      "tenancy": "2019-03-02 15:59:59",
      "user_id": "666ce2538cd942ce9dfed80d5885f0ae",
      "vpc_id": "dec986af-e87b-4d86-9d79-7e1ff0d8400f"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
