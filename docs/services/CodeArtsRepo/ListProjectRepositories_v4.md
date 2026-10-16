# ListProjectRepositories

获取项目下仓库列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/projects/{{project_id}}/repositories`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
  --order_by
    optional    string    query    **参数解释：**
    排序字段。
    **取值范围：**
    - id，仓库ID。
    - name，仓库名称。
    - created_at，创建时间。
    - updated_at，更新时间。
    **约束限制：**
    不涉及。
    **默认取值：**
    updated_at。
  --search
    optional    string    query    **参数解释：**
    仓库名称搜索关键字。
    **取值范围：**
    不涉及。
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  --sort
    optional    string    query    **参数解释：**
    排序字段。
    **取值范围：**
    - asc，升序。
    - desc，逆序。
    **约束限制：**
    不涉及。
    **默认取值：**
    desc。
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo ListProjectRepositories/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListProjectRepositories/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "order_by": "value",
    "search": "value",
    "sort": "value"
  }
}
```

```bash
hcloud CodeArtsRepo ListProjectRepositories/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "archived": false,
    "develop_mode": "normal",
    "id": 2112041493,
    "name": "test3",
    "name_with_namespace": "3e1f6634946144c2b1ccb46fb8152b8f / test3",
    "namespace": "3e1f6634946144c2b1ccb46fb8152b8f/test3",
    "path": "test3",
    "security": "internal",
    "status": "0",
    "visibility": "private"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
