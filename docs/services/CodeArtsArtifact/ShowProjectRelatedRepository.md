# ShowProjectRelatedRepository

调用该接口可以快速查询项目列表信息，包含仓库和项目的关联关系，以便于仓库的管理和协作。

- 云服务：CodeArtsArtifact（CodeArtsArtifact）
- 接口版本：v2
- 请求方式：`GET /v5/maven/project/repository`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    **参数解释**：
    分页查询每页的数据量。
    **约束限制**：
    不涉及。
    **取值范围**：
    1-2147483647
    **默认取值**：
    10
  --offset
    optional    integer    query    **参数解释**：
    分页查询的起始位置。
    **约束限制**：
    不涉及。
    **取值范围**：
    0-2147483647
    **默认取值**：
    0
  --repo_id
    optional    string    query    **参数解释**：
    仓库ID，格式为{region}\_{domainId}\_{format}_{sequence}。可以从“私有依赖库首页 > 仓库概览 > 仓库地址url”中获取，最后两个“/”中间的字符串即为仓库ID。如仓库地址：https://devrepo.devcloud.abcde.abc.xyz.com/artgalaxy/abcde_09d2ca2f5080d5b60f51c00ae5bad0a0_maven_2_50/，其中abcde_09d2ca2f5080d5b60f51c00ae5bad0a0_maven_2_50即为仓库ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    仓库ID格式中的format支持以下值：
    - npm
    - go
    - pypi
    - rpm
    - composer
    - maven
    - debian
    - conan
    - nuget
    - docker2
    - cocoapods
    **默认取值**：
    不涉及。
  --search_name
    optional    string    query    **参数解释**：
    项目名称，支持模糊查询。
    **约束限制**：
    不涉及。
    **取值范围**：
    最大200个字符。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud CodeArtsArtifact ShowProjectRelatedRepository --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsArtifact ShowProjectRelatedRepository --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "repo_id": "value",
    "search_name": "value"
  }
}
```

```bash
hcloud CodeArtsArtifact ShowProjectRelatedRepository --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    **参数解释**：
    查询项目列表成功或失败的状态。
    **取值范围**：
    - success：查询项目列表成功。
    - error：查询项目列表失败。
  trace_id
    string    **参数解释**：
    请求ID，当前请求的唯一标识。
    **取值范围**：
    数字及中划线（-）组成的字符串。
  result.id
    string    **参数解释**： 
    项目的序号。
    **取值范围**：
    不涉及。
  result.name
    string    **参数解释**：
    项目的名称。
    **取值范围**：
    不涉及。
  result.status
    string    **参数解释**：
    项目的状态（该参数无返回值，请忽略）。
    **取值范围**：
    该参数无返回值，请忽略。
  result.project_id
    string    **参数解释**：
    项目ID。
    **取值范围**：
    不涉及。
  result.created_time
    string    **参数解释**：
    项目的创建时间。
    **取值范围**：
    格式为yyyy-MM-dd HH:mm:ss。
  result.repository_num
    integer    **参数解释**：
    仓库数量。
    **取值范围**：
    不涉及。
  result.total
    integer    **参数解释**：
    项目总数（该参数无返回值，请忽略）。
    **取值范围**：
    该参数无返回值，请忽略。
  result.repository_id
    string    **参数解释**：
    仓库ID。
    **取值范围**：
    不涉及。
  result.region
    string    **参数解释**：
    项目所属的区域。
    **取值范围**：
    不涉及。
  result.domain_id
    string    **参数解释**：
    租户ID。
    **取值范围**：
    不涉及。
  result.ids.[N]
    array<string>    **参数解释**：
    项目的序号列表（该参数无返回值，请忽略）。
    **取值范围**：
    该参数无返回值，请忽略。
  result.total_records
    integer    **参数解释**：
    项目总数。
    **取值范围**：
    不涉及。
  result.associated
    boolean    **参数解释**：
    请求参数中的仓库ID是否关联到本项目。
    **取值范围**：
    - true：关联到本项目。
    - false：未关联到本项目。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "associated": true,
    "created_time": "string",
    "domain_id": "string",
    "id": "string",
    "ids": [
      "string"
    ],
    "name": "string",
    "project_id": "string",
    "project_info": [
      null
    ],
    "region": "string",
    "repository_id": "string",
    "repository_num": 0,
    "status": "string",
    "total": 0,
    "total_records": 0
  },
  "status": "success",
  "trace_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
