# ListAllSecurityGroup

根据条件查询ManageOne下的安全组列表。


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/orchestration/v3.0/fcvpc/internal/securitygroup-list`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言信息。
  --cloud_infra_id
    optional    string    body    云资源池ID。
  --id
    optional    string    body    根据安全组ID名称搜索。支持模糊搜索。
  --limit
    optional    string    body    每页显示的条目数量，必须是正整数。
  --name
    optional    string    body    根据安全组名称搜索。支持模糊搜索。
  --project_id
    optional    string    body    项目ID。
  --region_id
    optional    string    body    地域ID。
  --start
    optional    string    body    分页查询的起始位置，必须是非负整型数。
  --user_id
    optional    string    body    用户ID。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListAllSecurityGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListAllSecurityGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cloud_infra_id": "value",
    "id": "value",
    "limit": "value",
    "name": "value",
    "project_id": "value",
    "region_id": "value",
    "start": "value",
    "user_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListAllSecurityGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "security_groups": [
    {
      "cloud_infra_id": "cn-global-1",
      "created_at": "2023-01-01T12:00:00Z",
      "description": "Example security group",
      "id": "123",
      "name": "sg.example",
      "project_id": "proj123",
      "region": "FM-REGION-1",
      "updated_at": "2023-01-01T12:00:00Z",
      "user_id": "user123"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
