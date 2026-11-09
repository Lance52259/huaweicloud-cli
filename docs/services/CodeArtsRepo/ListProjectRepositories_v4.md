# ListProjectRepositories

获取项目下仓库列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/projects/{{project_id}}/repositories`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo ListProjectRepositories/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListProjectRepositories/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo ListProjectRepositories/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].id
    integer    **参数解释：**
    仓库ID
    **约束限制：**
    不涉及。
  [N].name
    string    **参数解释：**
    仓库名称。
    **约束限制：**
    不涉及。
  [N].namespace
    string    **参数解释：**
    命名空间。
    **约束限制：**
    不涉及。
  [N].path
    string    **参数解释：**
    仓库路径。
    **约束限制：**
    不涉及。
  [N].develop_mode
    string    **参数解释：**
    开发模式。
    枚举值：normal：合并请求模式；CR：变更请求模式。
    **约束限制：**
    不涉及。
  [N].visibility
    string    **参数解释：**
    仓库可见性。
    枚举值：private：私有；internal：内部公开；public：公开。
    **约束限制：**
    不涉及。
  [N].security
    string    **参数解释：**
    安全级别。
    枚举值：product_internal：项目内公开；tenant_internal：租户内公开。
    **约束限制：**
    不涉及。
  [N].name_with_namespace
    string    **参数解释：**
    包含命名空间的仓库名称。
    **约束限制：**
    不涉及。
  [N].archived
    boolean    **参数解释：**
    是否归档。true：已归档；false：未归档。
    **约束限制：**
    不涉及。
  [N].status
    string    **参数解释：**
    仓库状态。
    **约束限制：**
    不涉及。
```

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
