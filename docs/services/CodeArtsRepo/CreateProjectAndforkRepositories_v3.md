# CreateProjectAndforkRepositories

创建仓库后fork仓库 传入参数：仓库名、是否导入项目成员、归属项目

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`POST /v2/projects/repositories/fork`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_name
    required    string    body    项目名称，取值范围：可以输入英文大小写字母、数字、连字符、下划线，且必须以字母开头
  --repo_name
    required    string    body    仓库名称，取值范围：可以输入英文大小写字母、数字、连字符、下划线，且必须以字母开头
  --template_id
    required    string    body    复制模板的ID
  --external_project_info.external_key_message
    optional    string    body    第三方保存在代码托管的关键信息
  --external_project_info.external_service
    optional    string    body    外部服务名称
  --import_members
    optional    integer    body    是否导入项目成员，取值范围：0->不导入项目成员，1->导入项目成员
  --type
    optional    string    body    项目类型，scrum
  --visibility_level
    optional    integer    body    仓库可见性：
     *私有仓库：仓库仅对仓库成员可见，仓库成员可读写和访问仓库，取值范围为0
     *公开仓库：
      1.项目内成员只读仓库：仓库对项目内成员公开只读，并项目内成员可在项目下和代码组下的仓库列表中查看和搜索，取值范围为10
      2.租户内成员只读仓库：仓库对租户内成员公开只读，并租户内成员可在项目下和代码组下的仓库列表中查看和搜索，取值范围为10
      3.所有访客只读仓库：仓库对所有访客公开只读，并所有访客可在项目下和代码组下的仓库列表中查看和搜索，取值范围为20
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo CreateProjectAndforkRepositories/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo CreateProjectAndforkRepositories/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "external_project_info": {
      "external_key_message": "value",
      "external_service": "value"
    },
    "import_members": 1,
    "project_name": "value",
    "repo_name": "value",
    "template_id": "value",
    "type": "value",
    "visibility_level": 1
  }
}
```

```bash
hcloud CodeArtsRepo CreateProjectAndforkRepositories/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error.code
    string    错误码
  error.message
    string    错误信息
  result.projectUuid
    string    项目ID，获取方式请参见[获取项目ID](codehub_api_0014.xml)。
  result.repositoryUuid
    string    仓库UUID
  status
    string    响应状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "projectUuid": "278a03286efe45c6b788122bfc166976",
    "repositoryUuid": "9a780fd55cd64333b668ba26132629d2"
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
