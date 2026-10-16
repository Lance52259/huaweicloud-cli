# ConfirmTmsResourceInstances

使用标签过滤实例，标签管理服务需要提供按标签过滤各服务实例并汇总显示在列表中，需要各服务提供查询能力。

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/waf/{{resource_type}}/resource-instances/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_type
    required    string    path    **参数解释：**
    资源类型，目前支持waf-instance，waf
    **约束限制：**
    不涉及
    **取值范围：**
    - waf
    - waf-instance
    **默认取值：**
    不涉及
  --action
    optional    string    body    操作标识
  --limit
    optional    integer    body    查询记录数，默认为1000
  --matches.[N].key
    optional    string    body    标签键
  --matches.[N].value
    optional    string    body    标签值
  --not_tags.[N].key
    optional    string    body    标签键
  --not_tags.[N].values.[N]
    optional    array<string>    body    标签值列表
  --not_tags_any.[N].key
    optional    string    body    标签键
  --not_tags_any.[N].values.[N]
    optional    array<string>    body    标签值列表
  --offset
    optional    integer    body    索引位置，默认为0
  --sys_tags.[N].key
    optional    string    body    标签键
  --sys_tags.[N].values.[N]
    optional    array<string>    body    标签值列表
  --tags.[N].key
    optional    string    body    标签键
  --tags.[N].values.[N]
    optional    array<string>    body    标签值列表
  --tags_any.[N].key
    optional    string    body    标签键
  --tags_any.[N].values.[N]
    optional    array<string>    body    标签值列表
  --without_any_tag
    optional    string    body    无任何标签的资源筛选标识
```

## 请求示例

1. 执行 `hcloud WAF ConfirmTmsResourceInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF ConfirmTmsResourceInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "limit": 1,
    "matches": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "not_tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "not_tags_any": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "offset": 1,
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
    "tags_any": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "without_any_tag": "value"
  },
  "path": {
    "project_id": "value",
    "resource_type": "value"
  }
}
```

```bash
hcloud WAF ConfirmTmsResourceInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    资源总数
  resources.[N].resource_id
    string    资源id
  resources.[N].resource_name
    string    资源名称
  resources.[N].resource_detail
    object    资源细节
  resources.[N].tags.[N].key
    string    标签键
  resources.[N].tags.[N].value
    string    标签值
  resources.[N].sysTags.[N].key
    string    标签键
  resources.[N].sysTags.[N].value
    string    标签值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "resource_detail": {
        "create_time": "2023-09-01T10:00:00Z",
        "status": "running",
        "type": "ECS"
      },
      "resource_id": "res-123456",
      "resource_name": "server-01",
      "sysTags": [
        {
          "key": "sys_owner",
          "value": "system"
        }
      ],
      "tags": [
        {
          "key": "environment",
          "value": "production"
        },
        {
          "key": "department",
          "value": "IT"
        }
      ]
    }
  ],
  "total_count": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
