# ListAllOpsEvaluationTaskTmsTags

该接口用于查询账号下所有评估任务的TMS标签列表，支持分页查询。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/evaluation-tasks/tags`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    -
  --offset
    optional    integer    query    -
```

## 请求示例

```bash
hcloud AgentArts ListAllOpsEvaluationTaskTmsTags --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tags.[N].key
    string    **参数解释：**
    标签键。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  tags.[N].values.[N]
    array<string>    **参数解释：**
    标签值列表，表示匹配该键下任意一个值的资源。数组元素为字符串类型，表示标签值。value以*开头时使用LIKE模糊匹配（contains），否则使用精确匹配。values为空列表时表示any_value（匹配该key下任意value）。
    **约束限制：**
    数组元素最小数量为0，最大数量为20。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  sys_tags.[N].key
    string    **参数解释：**
    标签键。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  sys_tags.[N].values.[N]
    array<string>    **参数解释：**
    标签值列表，表示匹配该键下任意一个值的资源。数组元素为字符串类型，表示标签值。value以*开头时使用LIKE模糊匹配（contains），否则使用精确匹配。values为空列表时表示any_value（匹配该key下任意value）。
    **约束限制：**
    数组元素最小数量为0，最大数量为20。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  total_count
    integer    **参数解释：**
    用户标签总数数量（分页后的总数），取值为分页前tags数组的长度。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "sys_tags": [
    {
      "key": "string",
      "values": [
        "string"
      ]
    }
  ],
  "tags": [
    {
      "key": "string",
      "values": [
        "string"
      ]
    }
  ],
  "total_count": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    {
      "error_code": "A.xxx",
      "error_msg": "A-xxxx"
    },
    {
      "error_code": "B.xxx",
      "error_msg": "B-xxxx"
    },
    {
      "error_code": "C.xxx",
      "error_msg": "C-xxxx"
    }
  ],
  "encoded_authorization_message": "xxxx",
  "error_code": "AgentArts.xxx",
  "error_msg": "AgentArts-xxxx"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "details": [
    {
      "error_code": "A.xxx",
      "error_msg": "A-xxxx"
    },
    {
      "error_code": "B.xxx",
      "error_msg": "B-xxxx"
    },
    {
      "error_code": "C.xxx",
      "error_msg": "C-xxxx"
    }
  ],
  "encoded_authorization_message": "xxxx",
  "error_code": "AgentArts.xxx",
  "error_msg": "AgentArts-xxxx"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "A.xxx",
      "error_msg": "A-xxxx"
    },
    {
      "error_code": "B.xxx",
      "error_msg": "B-xxxx"
    },
    {
      "error_code": "C.xxx",
      "error_msg": "C-xxxx"
    }
  ],
  "encoded_authorization_message": "xxxx",
  "error_code": "AgentArts.xxx",
  "error_msg": "AgentArts-xxxx"
}
```
### 错误响应示例（HTTP 429）

```json
{
  "details": [
    {
      "error_code": "A.xxx",
      "error_msg": "A-xxxx"
    },
    {
      "error_code": "B.xxx",
      "error_msg": "B-xxxx"
    },
    {
      "error_code": "C.xxx",
      "error_msg": "C-xxxx"
    }
  ],
  "encoded_authorization_message": "xxxx",
  "error_code": "AgentArts.xxx",
  "error_msg": "AgentArts-xxxx"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    {
      "error_code": "A.xxx",
      "error_msg": "A-xxxx"
    },
    {
      "error_code": "B.xxx",
      "error_msg": "B-xxxx"
    },
    {
      "error_code": "C.xxx",
      "error_msg": "C-xxxx"
    }
  ],
  "encoded_authorization_message": "xxxx",
  "error_code": "AgentArts.xxx",
  "error_msg": "AgentArts-xxxx"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
