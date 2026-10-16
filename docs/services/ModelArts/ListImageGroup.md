# ListImageGroup

查询用户镜像列表接口用于查询用户镜像信息概览，以镜像名称作为聚合的信息。该接口适用于以下场景：当用户需要管理多个镜像或了解各镜像的基本信息时，可通过此接口获取镜像列表及其概览信息。使用该接口的前提条件是用户具备镜像管理权限，并且镜像已存在。查询操作完成后，将返回用户所有镜像的列表，包括镜像名称、版本、状态等信息。若镜像不存在或用户无权限访问，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/images/group`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    **参数解释**：每一页显示的镜像实例数量。
    **约束限制**：不涉及。
    **取值范围**：正整数。
    **默认取值**：200。
  --name
    optional    string    query    **参数解释**：镜像名称。
    **约束限制**：不涉及。
    **取值范围**：长度限制为512个字符，支持小写字母、数字、中划线、下划线和点。
    **默认取值**：不涉及。
  --name_fuzzy_match
    optional    boolean    query    **参数解释**：镜像名称是否模糊匹配查询。
    **约束限制**：不涉及。
    **取值范围**：布尔类型：
    - true：支持模糊匹配查询。
    - false：不支持模糊匹配查询。
    
    **默认取值**：true。
  --namespace
    optional    string    query    **参数解释**：镜像所属组织，可以在SWR控制台“组织管理”创建和查看。
    **约束限制**：不涉及。
    **取值范围**：长度限制为64个字符，支持大小写字母、数字、中划线、下划线和点号，且必须是小写字母开头。
    **默认取值**：不涉及。
  --offset
    optional    integer    query    **参数解释**：分页记录的起始位置偏移量。
    **约束限制**：不涉及。
    **取值范围**：非负整数。
    **默认取值**：0。
  --swr_instance_id
    optional    string    query    **参数解释**：企业版SWR仓库ID。
    **参数约束**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --type
    optional    string    query    **参数解释**：镜像类型。
    **约束限制**：不涉及。
    **取值范围**：枚举类型，取值如下：
    - BUILD_IN：系统内置镜像。
    - DEDICATED：用户保存的镜像。
    
    **默认取值**：不涉及。
  --workspace_id
    optional    string    query    **参数解释**：工作空间ID。[获取方法请参见[查询工作空间列表](ListWorkspace.xml)。](tag:hc)未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
    **约束限制**：不涉及。
    **取值范围**：0或32位仅包含字符0-9或小写字母a-z的字符串。
    **默认取值**：0。
```

## 请求示例

1. 执行 `hcloud ModelArts ListImageGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ListImageGroup --skeleton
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
    "name_fuzzy_match": true,
    "namespace": "value",
    "offset": 1,
    "swr_instance_id": "value",
    "type": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud ModelArts ListImageGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  current
    integer    **参数解释**：当前页数。
    **取值范围**：正整数。
  data.[N].name
    string    **参数解释**：镜像名称。
    **取值范围**：不涉及。
  data.[N].create_at
    integer    **参数解释**：镜像创建的时间，单位：UTC毫秒。
    **取值范围**：不涉及。
  data.[N].namespace
    string    **参数解释**：镜像所属的SWR组织。
    **取值范围**：不涉及。
  data.[N].update_at
    integer    **参数解释**：镜像最后更新的时间，单位：UTC毫秒。
    **取值范围**：不涉及。
  data.[N].version_count
    integer    **参数解释**：镜像版本个数。
    **取值范围**：不涉及。
  data.[N].description
    string    **参数解释**：镜像描述信息。
    **取值范围**：不涉及。
  data.[N].read_me
    string    **参数解释**：镜像指导。
    **取值范围**：不涉及。
  data.[N].icon_name
    string    **参数解释**：镜像图标名称。
    **取值范围**：不涉及。
  data.[N].id
    string    **参数解释**：镜像id。
    **取值范围**：不涉及。
  data.[N].swr_instance_name
    string    **参数解释**：SWR企业版镜像仓库名称。
    **取值范围**：不涉及。
  data.[N].swr_instance_id
    string    **参数解释**：SWR企业版镜像仓库ID。
    **取值范围**：不涉及。
  pages
    integer    **参数解释**：总的页数。
    **取值范围**：正整数。
  size
    integer    **参数解释**：每一页的数量。
    **取值范围**：正整数。
  total
    integer    **参数解释**：总的记录数量。
    **取值范围**：非负整数。
  is_swr_enterprise
    boolean    **参数解释**：当前账号是否存在swr企业版镜像。
    **约束限制**：true或false。
    **取值范围**：布尔类型
    **默认取值**：false。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "current": 1,
  "data": [
    {
      "create_at": 1652878011643,
      "name": "123",
      "namespace": "cnnorth7-infer-model-dev",
      "update_at": 1652878531791,
      "version_count": 1
    },
    {
      "create_at": 1671708630448,
      "name": "pytorch_1_8",
      "namespace": "op_svc_modelarts_container2",
      "update_at": 1671708630448,
      "version_count": 1
    },
    {
      "create_at": 1671093486722,
      "name": "mock-service-python",
      "namespace": "mock-service1",
      "update_at": 1671093486722,
      "version_count": 1
    }
  ],
  "pages": 1,
  "size": 3,
  "total": 3
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
