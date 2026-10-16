# ShowProject

获取项目详情

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Bucket-Name
    optional    string    header    X-Bucket-Name
  --X-Namespace-Name
    optional    string    header    X-Namespace
  --eihealth_project_id
    required    string    path    平台项目ID，您可以在平台单击所需的项目名称，进入项目设置页面查看。
```

## 请求示例

```bash
hcloud eiHealth ShowProject/v1 --cli-profile=profileName --project_id=value --eihealth_project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    项目id
  name
    string    项目名称
  obs_bucket_name
    string    项目桶名
  swr_namespace
    string    项目组织名
  creator
    string    项目所有者
  role
    string    当前用户在该项目上的角色
  roles.[N].role_type
    string    项目角色名
  roles.[N].users.[N].id
    string    项目成员用户id
  roles.[N].users.[N].name
    string    项目成员用户名
  size
    integer    项目桶存储量
  status
    string    项目状态
  tags.[N]
    array<string>    标签列表
  description
    string    项目描述
  create_time
    string    项目创建时间
  update_time
    string    项目更新时间
  delete_time
    string    请求删除时间
  is_core
    boolean    是否为核心项目
  storage_quota
    integer    项目数据容量配额，-1表示无容量限制
  storage_tenant
    string    **参数解释**：
    空间桶来源租户。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "2020-09-10T10:07:17Z",
  "creator": "demo-user",
  "delete_time": "2020-09-10T10:07:17Z",
  "description": "This is demo project",
  "id": "fce1376b-72f9-4d15-9f95-9b533cb96fda",
  "name": "demo-project",
  "obs_bucket_name": "eihealth-demo-project-sjdj3",
  "role": "Admin",
  "roles": [
    {
      "role_type": "Admin",
      "users": [
        {
          "id": "adb1376b-72f9-4d15-9f95-9b533cb96dce",
          "name": "demo-user"
        }
      ]
    }
  ],
  "size": 1123243535,
  "status": "TO_BE_DELETED",
  "swr_namespace": "eihealth-demo-project-sjdj3",
  "tags": [
    "tag1"
  ],
  "update_time": "2020-09-10T10:07:17Z"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
