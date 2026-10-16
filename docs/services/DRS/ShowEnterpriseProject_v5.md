# ShowEnterpriseProject

查询企业项目列表。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/enterprise-projects`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --domain_id
    optional    string    query    IAM用户所属帐号ID。op_service权限必须携带此参数，非op_service权限可不携带此参数。
  --limit
    optional    integer    query    每页显示的条目数量。默认为10，取值范围【1-1000】
  --name
    optional    string    query    企业项目名称，支持模糊搜索。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset 大于等于 0。默认为0
```

## 请求示例

1. 执行 `hcloud DRS ShowEnterpriseProject/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS ShowEnterpriseProject/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "domain_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

```bash
hcloud DRS ShowEnterpriseProject/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数。
  enterprise_project_list.[N].id
    string    企业项目ID，0表示默认企业项目。
  enterprise_project_list.[N].name
    string    企业项目名称。
  enterprise_project_list.[N].description
    string    描述。
  enterprise_project_list.[N].status
    string    企业项目状态。
    - 1：启用
    - 2：停用
  enterprise_project_list.[N].created_at
    string    创建时间，例如：2023-01-20T07:18:26Z
  enterprise_project_list.[N].updated_at
    string    更新时间，例如：2023-03-01T09:42:02Z
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 113,
  "enterprise_project_list": [
    {
      "id": "0",
      "name": "default",
      "status": "1"
    },
    {
      "created_at": "2023-01-20T07:18:26Z",
      "id": "2d8315f3-f25f-4481-a867-b7ef05a4b9c2",
      "name": "eps_test_new_改名",
      "status": "1",
      "updated_at": "2023-01-20T15:32:29Z"
    },
    {
      "created_at": "2022-09-27T02:41:22Z",
      "id": "81b344c4-5644-485b-8ea7-398f3b8013cf",
      "name": "(!@$%^-_=+[{}]:,./?~#*;|)",
      "status": "1",
      "updated_at": "2023-03-01T09:42:02Z"
    },
    {
      "created_at": "2022-02-25T08:04:44Z",
      "id": "59add094-0be7-49d0-a3ee-22de62f7eb4c",
      "name": "DDS-test01_01",
      "status": "1",
      "updated_at": "2022-07-13T03:45:24Z"
    },
    {
      "created_at": "2022-02-25T07:39:05Z",
      "description": "gaussdb_test02",
      "id": "6e2795dd-6fd1-4413-9038-cf1c1acc0940",
      "name": "gaussdb_test02",
      "status": "1",
      "updated_at": "2022-02-25T07:39:05Z"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10000001",
  "error_msg": "Failed."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
