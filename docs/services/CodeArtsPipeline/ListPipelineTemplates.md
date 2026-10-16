# ListPipelineTemplates

查询流水线模板列表

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`POST /v5/{{tenant_id}}/api/pipeline-templates/list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --tenant_id
    required    string    path    租户ID
  --is_system
    optional    boolean    body    **参数解释**：
    是否系统模板。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：是系统模板
    - false：不是系统模板。
    **默认取值**：
    不涉及。
  --language
    optional    string    body    **参数解释**：
    模板语言。
    **约束限制**：
    不涉及。
    **取值范围**：
    - java。
    - python。
    - nodejs。
    - go。
    - net。
    - cpp。
    - php。
    - other。
    - none。
    **默认取值**：
    不涉及。
  --limit
    optional    integer    body    **参数解释**：
    每次查询的条目数量。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于等于0。
    **默认取值**：
    默认为10。
  --name
    optional    string    body    **参数解释**：
    模板名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --offset
    optional    integer    body    **参数解释**：
    偏移量，表示从此偏移量开始查询。
    **约束限制**：
    不涉及。
    **取值范围**：
    offset大于等于0。
    **默认取值**：
    默认为0。
  --sort_dir
    optional    string    body    **参数解释**：
      排序类型，非必选。
    **约束限制**：
    不涉及。
    **取值范围**：
    - asc：按排序字段升序。
    - desc：按排序字段降序。
    **默认取值**：
    不涉及。
  --sort_key
    optional    string    body    **参数解释**：
    用于排序的字段，非必选。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud CodeArtsPipeline ListPipelineTemplates --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsPipeline ListPipelineTemplates --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "is_system": true,
    "language": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value"
  },
  "path": {
    "tenant_id": "value"
  }
}
```

```bash
hcloud CodeArtsPipeline ListPipelineTemplates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "limit": 3,
  "offset": 0,
  "templates": [
    {
      "create_time": 1671172288000,
      "creator_id": "Cloud Pipeline",
      "creator_name": "Cloud Pipeline",
      "description": "Serverless-maven编译构建、打包部署模板",
      "domain_id": "Cloud Pipeline",
      "icon": "maven60",
      "id": "e908740fe06e44a28f30c0f3c81b2ad5",
      "is_collect": true,
      "is_show_source": null,
      "is_system": true,
      "language": "Java",
      "manifest_version": "3.0",
      "name": "Serverless-maven编译部署",
      "region": "Cloud Pipeline",
      "stages": [
        {
          "name": "构建和检查",
          "sequence": 0
        },
        {
          "name": "部署和测试",
          "sequence": 1
        }
      ],
      "update_time": 1677640980000,
      "updater_id": "e908740fe06e44a28f30c0f3c81b2ad5"
    },
    {
      "create_time": 1671172288000,
      "creator_id": "Cloud Pipeline",
      "creator_name": "Cloud Pipeline",
      "description": "使用Node构建容器镜像，推送到SWR存储",
      "domain_id": "Cloud Pipeline",
      "icon": "npm60",
      "id": "ac3b3b9a6cb64ef6b732c8f8459ab578",
      "is_collect": true,
      "is_show_source": null,
      "is_system": true,
      "language": "Node.js",
      "manifest_version": "3.0",
      "name": "Node构建容器镜像",
      "region": "Cloud Pipeline",
      "stages": [
        {
          "name": "构建",
          "sequence": 0
        }
      ],
      "update_time": 1677640980000,
      "updater_id": "ac3b3b9a6cb64ef6b732c8f8459ab578"
    },
    {
      "create_time": 1680769082000,
      "creator_id": "system",
      "creator_name": "system",
      "description": "流水线新手体验模板",
      "domain_id": "Cloud Pipeline",
      "icon": null,
      "id": "8ea4d170ba0d45d9b1b647a9780ebcf8",
      "is_collect": false,
      "is_show_source": null,
      "is_system": true,
      "language": "java",
      "manifest_version": "3.0",
      "name": "新手上路",
      "region": "Cloud Pipeline",
      "stages": [
        {
          "name": "代码检查",
          "sequence": 0
        },
        {
          "name": "构建阶段",
          "sequence": 1
        },
        {
          "name": "部署发布",
          "sequence": 2
        }
      ],
      "update_time": 1680770243000,
      "updater_id": "Cloud Pipeline"
    }
  ],
  "total": 19
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
