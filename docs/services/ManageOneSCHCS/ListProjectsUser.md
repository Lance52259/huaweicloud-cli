# ListProjectsUser

查询资源空间关联的用户列表。

curl命令调用示例:

```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://ip:port/rest/vdc/v3.1/projects/59403875640e460a8a7fd1d52aca3e22/users"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|240次/分钟|
|吞吐量|20次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vdc/v3.1/projects/{{project_id}}/users`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    该参数已废弃，接口返回资源空间关联的的所有用户，不用分页。
  --name
    optional    string    query    用户名，长度为1到32位，只能包含字母、数字、下划线、“@”和“.”。
  --role_tag
    optional    string    query    IAM角色名列表，默认查询所有可见范围内的角色。
  --sort_dir
    optional    string    query    排序方向，取值范围asc，desc。
  --sort_key
    optional    string    query    排序字段，支持按name字段排序。
  --start
    optional    integer    query    该参数已废弃，接口返回资源空间关联的的所有用户，不用分页。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListProjectsUser --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListProjectsUser --skeleton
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
    "role_tag": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start": 1
  }
}
```

```bash
hcloud ManageOneSCHCS ListProjectsUser --cli-profile=profileName --cli-jsonInput=request.json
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
      "description": "",
      "domain_id": "cbebd8695e07400d97afedf2a1e96fd9",
      "enabled": "true",
      "id": "9ffabc852acf437b8300fa11d631a4b3",
      "name": "CodeCheck_zts",
      "roles": [
        {
          "display_name": "VDC管理员",
          "id": "00000000-0000-0000-0000-000000000001",
          "name": "vdcServiceManager",
          "user_role_type": "XA"
        },
        {
          "display_name": "VDC管理员",
          "id": "00000000-0000-0000-0000-000000000001",
          "name": "vdcServiceManager",
          "user_role_type": "AX"
        }
      ],
      "vdc_id": "2eee1435-7074-4a55-83e6-3e14b62f5c20",
      "vdc_name": "CodeCheck_zts"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
