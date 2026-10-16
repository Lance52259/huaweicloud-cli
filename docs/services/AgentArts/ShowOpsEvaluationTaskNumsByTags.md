# ShowOpsEvaluationTaskNumsByTags

该接口用于根据标签统计评估任务资源实例数量。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`POST /v1/evaluation-tasks/resource-instances/count`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --matches.[N].key
    optional    string    body    **参数解释：**
    匹配字段名。支持以下值：
    - resource_name：按资源名称前缀模糊匹配（LIKE value%）。value为空字符串时精确匹配空串（多数资源名称非空，返回空列表）。
    - resource_id：按资源ID精确匹配。value为空字符串时返回空列表。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --matches.[N].value
    optional    string    body    **参数解释：**
    匹配值。resource_name使用前缀模糊匹配，resource_id使用精确匹配。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度0~255个字符。
    **默认取值：**
    不涉及。
  --sys_tags.[N].key
    optional    string    body    **参数解释：**
    标签键。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --sys_tags.[N].values.[N]
    optional    array<string>    body    **参数解释：**
    标签值列表，表示匹配该键下任意一个值的资源。数组元素为字符串类型，表示标签值。value以*开头时使用LIKE模糊匹配（contains），否则使用精确匹配。values为空列表时表示any_value（匹配该key下任意value）。
    **约束限制：**
    数组元素最小数量为0，最大数量为20。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --tags.[N].key
    optional    string    body    **参数解释：**
    标签键。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --tags.[N].values.[N]
    optional    array<string>    body    **参数解释：**
    标签值列表，表示匹配该键下任意一个值的资源。数组元素为字符串类型，表示标签值。value以*开头时使用LIKE模糊匹配（contains），否则使用精确匹配。values为空列表时表示any_value（匹配该key下任意value）。
    **约束限制：**
    数组元素最小数量为0，最大数量为20。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --without_any_tag
    optional    boolean    body    **参数解释：**
    是否查询未打标签的资源。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：查询所有不带标签的资源，此时忽略tags和sys_tags字段。
    - false：正常按标签条件过滤。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud AgentArts ShowOpsEvaluationTaskNumsByTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts ShowOpsEvaluationTaskNumsByTags --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "matches": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "sys_tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "without_any_tag": true
  }
}
```

```bash
hcloud AgentArts ShowOpsEvaluationTaskNumsByTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    **参数解释：**
    符合条件的资源实例总数。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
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
