# ListApp

获取应用列表

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/apps`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --eihealth_project_id
    required    string    path    平台项目ID，您可以在平台单击所需的项目名称，进入项目设置页面查看。
  --name
    optional    string    query    应用名称
  --version
    optional    string    query    应用版本
```

## 请求示例

```bash
hcloud eiHealth ListApp/v1 --cli-profile=profileName --project_id=value --eihealth_project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  apps.[N].id
    string    应用id
  apps.[N].name
    string    应用名称
  apps.[N].eihealth_project_id
    string    **参数解释**：
    流程所属空间ID。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  apps.[N].eihealth_project_name
    string    **参数解释**：
    流程所属空间名称。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  apps.[N].version
    string    应用版本
  apps.[N].summary
    string    应用简述
  apps.[N].description
    string    应用描述
  apps.[N].labels.[N]
    array<string>    应用标签
  apps.[N].create_time
    string    创建应用时间
  apps.[N].update_time
    string    更新应用时间
  apps.[N].user_name
    string    创建应用的用户名
  apps.[N].source_project_name
    string    源项目名称
  apps.[N].source_resource_id
    string    源资源id
  apps.[N].icon
    string    图标base64编码
  count
    integer    应用总条数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apps": [
    {
      "create_time": "2021-01-30T02:34:36Z",
      "description": "description",
      "id": "baabcb56-5bb6-11eb-8a0d-fa163e3ddba1",
      "labels": [
        "labelA",
        "labelB"
      ],
      "name": "demo-app",
      "summary": "summary",
      "update_time": "2021-01-30T02:53:26Z",
      "user_name": "gwj-test-01",
      "version": "1.0.0"
    }
  ],
  "count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
