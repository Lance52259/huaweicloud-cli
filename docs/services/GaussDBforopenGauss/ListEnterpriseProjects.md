# ListEnterpriseProjects

查询企业项目列表。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/enterprise-projects`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
    - zh-cn 
    - en-us
    
    **默认取值**:
    en-us
  --limit
    optional    integer    query    **参数解释**:
    查询记录数。
    **约束限制**:
    不能为负数。
    **取值范围**:
    最小值为1，最大值为1000。
    **默认取值**:
    100
  --name_keyword
    optional    string    query    **参数解释**:
    企业项目名称关键字。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --offset
    optional    integer    query    **参数解释**:
    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询。
    **约束限制**:
    必须为数字，不能为负数。
    **取值范围**:
    不涉及。
    **默认取值**:
    默认为0（偏移0条数据，表示从第一条数据开始查询）。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ListEnterpriseProjects --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ListEnterpriseProjects --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name_keyword": "value",
    "offset": 1
  }
}
```

```bash
hcloud GaussDBforopenGauss ListEnterpriseProjects --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  enterprise_projects.[N].id
    string    **参数解释**:
    企业项目ID。
    **取值范围**:
    不涉及。
  enterprise_projects.[N].name
    string    **参数解释**:
    企业项目名称。
    **取值范围**:
    不涉及。
  enterprise_projects.[N].description
    string    **参数解释**:
    企业项目描述。
    **取值范围**:
    不涉及。
  enterprise_projects.[N].status
    string    **参数解释**:
    企业项目状态。
    **取值范围**:
    - 1：启用。
    - 2：停用。
  enterprise_projects.[N].created_at
    string    **参数解释**:
    创建时间，格式为UTC格式。如：2018-05-18T06:49:06Z。
    **取值范围**:
    不涉及。
  enterprise_projects.[N].updated_at
    string    **参数解释**:
    修改时间，格式为UTC格式。如：2018-05-28T02:21:36Z。
    **取值范围**:
    不涉及。
  total_count
    integer    **参数解释**:
    企业项目总数。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "enterprise_projects": [
    {
      "created_at": "2018-05-18T06:49:06Z",
      "description": "auto_test description",
      "id": "6fbcf2f3-3164-4d32-9a3e-a8886dc38c24",
      "name": "auto_test",
      "status": "1",
      "updated_at": "2018-05-28T02:21:36Z"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
