# ListProjectUsers

查询资源空间关联的用户列表。
接口已废弃，建议使用GET /rest/vdc/v3.1/projects/{project_id}/users替代。

curl命令调用示例:

```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://{endpoint}/rest/vdc/v3.0/projects/59403875640e460a8a7fd1d52aca3e22/users?start=0&limit=10"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|120次/分钟|
|吞吐量|20次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vdc/v3.0/projects/{{project_id}}/users`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    限制每页显示的条目数量，取值范围为1到100，默认为20。
  --name
    optional    string    query    用户名，长度为1到128位，只能包含字母、数字、下划线、“@”和“.”。
  --sort_dir
    optional    string    query    排序方向，取值范围asc，desc。
  --sort_key
    optional    string    query    排序字段，支持按name或userPermission字段排序。
  --start
    optional    integer    query    分页查询的起始位置，取值范围为0到2147483647，默认从0开始。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListProjectUsers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListProjectUsers --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start": 1
  }
}
```

```bash
hcloud ManageOneSCHCS ListProjectUsers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "areacode": "",
      "description": "xxx",
      "domain_id": "9d15876f884842c282aba14e53f7959e",
      "email": "",
      "enabled": "true",
      "id": "bebd99869c1d4eacb45c96deaa3ae136",
      "lock_at": "1699932209000",
      "name": "itfc-user3",
      "phone": "",
      "roles": [
        {
          "display_name": "VDC Admin",
          "id": "00000000-0000-0000-0000-000000000001",
          "name": "vdcServiceManager",
          "user_role_type": "XA"
        },
        {
          "display_name": "VDC Admin",
          "id": "00000000-0000-0000-0000-000000000001",
          "name": "vdcServiceManager",
          "user_role_type": "AX"
        }
      ],
      "vdc_id": "3712227b-070c-4ca1-b5ba-20ef6011490a",
      "vdc_name": "vdc_name"
    }
  ],
  "total": 8
}
```

## 常见错误码

该云服务暂无内置错误码数据。
