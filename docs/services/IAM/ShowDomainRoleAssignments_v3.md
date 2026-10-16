# ShowDomainRoleAssignments

该接口用于查询指定账号中的授权记录。
该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`GET /v3.0/OS-PERMISSION/role-assignments`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    query    待查询账号ID。
  --include_group
    optional    boolean    query    是否包含基于IAM用户所属用户组授权的记录，默认为true。当参数subject=user或者subject.user_id存在时生效。true：查询基于IAM用户授权、IAM用户所属用户组授权的记录。 false：仅查询基于IAM用户授权的记录。
  --is_inherited
    optional    boolean    query    是否包含基于所有项目授权的记录，默认为false。当参数scope=domain或者scope.domain_id存在时生效。true：查询基于所有项目授权的记录。 false：查询基于全局服务授权的记录。
  --page
    optional    integer    query    分页查询时数据的页数，查询值最小为1。需要与per_page同时存在。
  --per_page
    optional    integer    query    分页查询时每页的数据个数，取值范围为[1,50]。需要与page同时存在。
  --role_id
    optional    string    query    策略ID。
  --scope
    optional    string    query    授权范围，取值范围：project、domain、enterprise_project。该参数与scope.project_id、scope.domain_id、scope.enterprise_projects_id只能选择一个。
    > - 如需查看全局服务授权记录，scope取值domain或填写scope.domain_id。
    > - 如需查看基于所有资源的授权记录，scope取值为domain，且is_inherited取值为true
    > - 如需查看基于项目的授权记录，scope取值为project或填写scope.project_id。
    > - 如需查看基于企业项目的授权记录，scope取值为enterprise_project或填写scope.enterprise_project_id。
  --scope.domain_id
    optional    string    query    待查询账号ID。
  --scope.enterprise_projects_id
    optional    string    query    授权的企业项目ID。
  --scope.project_id
    optional    string    query    授权的项目ID。
  --subject
    optional    string    query    授权主体,取值范围：user、group、agency。该参数与subject.user_id、subject.group_id、subject.agency_id只能选择一个。
  --subject.agency_id
    optional    string    query    授权的委托ID。
  --subject.group_id
    optional    string    query    授权的用户组ID。
  --subject.user_id
    optional    string    query    授权的IAM用户ID。
```

## 请求示例

1. 执行 `hcloud IAM ShowDomainRoleAssignments/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAM ShowDomainRoleAssignments/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "domain_id": "value",
    "include_group": true,
    "is_inherited": true,
    "page": 1,
    "per_page": 1,
    "role_id": "value",
    "scope": "value",
    "scope.domain_id": "value",
    "scope.enterprise_projects_id": "value",
    "scope.project_id": "value",
    "subject": "value",
    "subject.agency_id": "value",
    "subject.group_id": "value",
    "subject.user_id": "value"
  }
}
```

```bash
hcloud IAM ShowDomainRoleAssignments/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    返回授权记录的总条数。
  role_assignments.[N].user.id
    string    IAM用户ID。
  role_assignments.[N].role.id
    string    权限ID。
  role_assignments.[N].group.id
    string    用户组ID。
  role_assignments.[N].agency.id
    string    委托ID。
  role_assignments.[N].scope.project.id
    string    IAM项目ID。
  role_assignments.[N].scope.domain.id
    string    全局服务ID。
  role_assignments.[N].scope.enterprise_project.id
    string    企业项目ID。
  role_assignments.[N].is_inherited
    boolean    是否基于所有项目授权。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "role_assignments": {
    "group": {
      "id": "07609e7eb200250a3f7dc003cb7a4e2d"
    },
    "is_inherited": true,
    "role": {
      "id": "11e5c42d20cc349a2b9e2f8afd253f50c"
    },
    "scope": {
      "domain": {
        "id": "d78cbac186b744899480f25bd022f468"
      }
    }
  },
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
