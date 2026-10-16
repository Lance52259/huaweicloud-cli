# ListOrganizationTree

查询组织结构

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/system/multi-account/organization-tree`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --fw_instance_id
    required    string    query    **参数解释**：
    防火墙ID，用户创建防火墙实例后产生的唯一ID，配置后可区分不同防火墙，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
  --limit
    optional    integer    query    **参数解释**：
    查询返回记录的数量限制
    **约束限制**：
    不涉及
    **取值范围**：
    1-2000
    **默认取值**：
    2000
  --marker
    optional    string    query    **参数解释**：
    分页标记
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --parent_id
    optional    string    query    **参数解释**：
    父节点（根或组织单元）的唯一标识符（ID）
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud CFW ListOrganizationTree --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW ListOrganizationTree --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "fw_instance_id": "value",
    "limit": 1,
    "marker": "value",
    "parent_id": "value"
  }
}
```

```bash
hcloud CFW ListOrganizationTree --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].delegated
    boolean    **参数解释**：
    是否已添加
    **取值范围**：
    不涉及
  data.[N].id
    string    **参数解释**：
    账号的唯一标识符
    **取值范围**：
    不涉及
  data.[N].name
    string    **参数解释**：
    账号名称
    **取值范围**：
    不涉及
  data.[N].org_type
    string    **参数解释**：
    组织节点类型
    **取值范围**：
    account
  data.[N].parent_id
    string    **参数解释**：
    父节点（根或组织单元）的唯一标识符（ID）
    **取值范围**：
    不涉及
  data.[N].urn
    string    **参数解释**：
    账号的统一资源名称
    **取值范围**：
    不涉及
  marker
    string    **参数解释**：
    分页标记
    **取值范围**：
    不涉及
  total
    integer    **参数解释**：
    总数
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "delegated": false,
      "id": "ou-5685cxqjfngoh898df28jm736x4ugvb2",
      "name": "test1",
      "org_type": "unit",
      "parent_id": "ou-xuyegm9ace9gqucy2sdlw821r22s2xo0",
      "urn": "organizations::52d4c977dc834434920af54060d74af4:ou:o-r0b4bh2jcr1ke7yn70uhwlp5d0ktwisb/ou-5685cxqjfngoh898df28jm736x4ugvb2"
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CFW.00200003",
  "error_msg": "参数错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
