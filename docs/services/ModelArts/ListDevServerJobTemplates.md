# ListDevServerJobTemplates

获取Lite Server Job模板列表接口用于获取可用的Lite Server Job模板列表。该接口适用于以下场景：当用户需要查看可用的Job模板，以便选择合适的模板来创建新的Lite Server任务时，可以通过此接口获取模板列表。查询操作完成后，接口将返回所有可用的Lite Server Job模板列表，包括模板ID、名称、描述等信息。若系统中无可用模板，接口将返回相应的信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/dev-servers/jobs/templates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    optional    string    query    **参数解释**：DevServerJob的模板id。
    **约束限制**：1 - 64字符，字母、数字和中划线。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --name
    optional    string    query    **参数解释**：DevServerJob的模板name。
    **约束限制**：字母、数字和中划线。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --type
    optional    string    query    **参数解释**：DevServerJob的模板类型。
    **约束限制**：字母、数字和中划线。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud ModelArts ListDevServerJobTemplates --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  current
    integer    **参数解释**：当前页数。
    **取值范围**：不涉及。
  data.[N].id
    string    **参数解释**：任务模板id。
    **取值范围**：不涉及。
  data.[N].name
    string    **参数解释**：任务模板名。
    **取值范围**：不涉及。
  data.[N].description
    string    **参数解释**：任务模板描述。
    **取值范围**：不涉及。
  data.[N].type
    string    **参数解释**：任务模板类型。
    **取值范围**：- COMMON  - LOG_COLLECT等。
  data.[N].flavor_type
    string    **参数解释**：规格类型。
    **取值范围**：-ASCEND_SNT9B   -ASCEND_SNT9C   -ASCEND_GENERIC。
  data.[N].params.[N].name
    string    **参数解释**：参数名称。
    **取值范围**：不涉及。
  data.[N].params.[N].description
    string    **参数解释**：参数描述。
    **取值范围**：不涉及。
  data.[N].params.[N].value
    string    **参数解释**：参数取值。
    **取值范围**：不涉及。
  data.[N].params.[N].visible
    string    **参数解释**：是否展示在console。
    **取值范围**：- true   -false。
  data.[N].params.[N].regex
    string    **参数解释**：正则校验。
    **取值范围**：不涉及。
  pages
    integer    **参数解释**：总的页数。
    **取值范围**：不涉及。
  size
    integer    **参数解释**：每一页的数量。
    **取值范围**：不涉及。
  total
    integer    **参数解释**：总的记录数量。
    **取值范围**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "current": 0,
  "data": [
    {
      "flavor_type": "ASCEND_GENERIC",
      "id": "2b087a09-e90d-414c-9b15-ffec45e400e9",
      "params": [
        {
          "description": "Configure the RoCE network uplink ports properly and set up the parameter plane network with correct IP addresses, subnet masks, and gateways.",
          "name": "JOB_ITEM_RDMA_CONFIG",
          "regex": "^[A-Za-z0-9-_]{1,128}$",
          "value": "Parameter Plane Network Configuration",
          "visible": "true"
        },
        {
          "description": "Detect and fix security vulnerabilities in the HCE2.0 system.",
          "name": "JOB_ITEM_SYSTEM_FIX",
          "regex": "^[A-Za-z0-9-_]{1,128}$",
          "value": "System Bug Fixes",
          "visible": "true"
        },
        {
          "description": "Timeout of RDMA_CONFIG job item",
          "name": "TIMEOUT_RDMA_CONFIG",
          "regex": "^[A-Za-z0-9-_]{1,128}$",
          "value": "300",
          "visible": "false"
        },
        {
          "description": "Timeout of SYSTEM_FIX job item",
          "name": "TIMEOUT_SYSTEM_FIX",
          "regex": "^[A-Za-z0-9-_]{1,128}$",
          "value": "300",
          "visible": "false"
        }
      ],
      "type": "ASCEND_SYSTEM_CONFIG"
    }
  ],
  "pages": 1,
  "size": 10,
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
