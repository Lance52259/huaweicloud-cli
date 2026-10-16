# ListImage

获取镜像列表

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/images`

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
    optional    string    query    镜像名称
  --show_empty
    optional    boolean    query    是否展示无镜像版本的镜像
  --type
    optional    string    query    镜像类型
```

## 请求示例

1. 执行 `hcloud eiHealth ListImage/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth ListImage/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "eihealth_project_id": "value",
    "project_id": "value"
  },
  "query": {
    "name": "value",
    "show_empty": true,
    "type": "value"
  }
}
```

```bash
hcloud eiHealth ListImage/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    镜像总数
  images.[N].name
    string    镜像名称
  images.[N].id
    string    镜像ID
  images.[N].eihealth_project_id
    string    **参数解释**：
    作业所属空间ID。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  images.[N].eihealth_project_name
    string    **参数解释**：
    作业所属空间名称。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  images.[N].type
    string    镜像类型
  images.[N].chip_type
    string    镜像芯片类型
  images.[N].description
    string    镜像描述
  images.[N].tags.[N]
    array<string>    镜像版本列表
  images.[N].user_name
    string    **参数解释**：
    创建镜像的用户名称。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  images.[N].user_id
    string    **参数解释**：
    创建镜像的用户ID。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  images.[N].create_type
    string    **参数解释**：
    创建方式。
    **约束限制**：
    不涉及
    **取值范围**：
    * PLATFORM_CREATED: 平台创建
    * SWR_SYNC: swr同步
    **默认取值**：
    不涉及
  images.[N].create_time
    string    镜像创建时间
  images.[N].update_time
    string    镜像更新时间
  images.[N].source_project_name
    string    源项目名称
  images.[N].source_project_id
    string    源项目id
  images.[N].source_resource_id
    string    源资源id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "images": [
    {
      "chip_type": "X86",
      "create_time": "2021-01-21T10:54:06Z",
      "description": "description",
      "id": "d4fc37ee-831d-4f64-afca-e2fd05f0824d",
      "name": "demoimage",
      "source_project_id": "d57g37ee-831d-4f64-afca-e2fd05f0824d",
      "source_project_name": "demo-project",
      "source_resource_id": "5f40782b-3804-4684-a009-253265dd4592",
      "tags": [
        "v1.1"
      ],
      "type": "APP",
      "update_time": "2021-01-21T10:54:06Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
