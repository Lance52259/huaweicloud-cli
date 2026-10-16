# ShowResRecallSet

查询给定workspaces_id和指定resource_id下的候选集。

- 云服务：RES（RES）
- 接口版本：v1
- 请求方式：`GET /v2.0/{{project_id}}/workspaces/{{workspace_id}}/resources/{{resource_id}}/result-set`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_id
    required    string    path    资源id
  --workspace_id
    required    string    path    工作空间id
  --use_type
    required    string    query    使用类型：
    - UI，基于用户推荐物品
    - UU，基于用户推荐用户
    - II，基于物品推荐物品
    - IU，基于物品推荐用户
```

## 请求示例

```bash
hcloud RES ShowResRecallSet --cli-profile=profileName --project_id=value --resource_id=value --workspace_id=value --use_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result_set.[N].availability
    integer    可用性
  result_set.[N].category
    string    类别
  result_set.[N].job_id
    string    作业编号
  result_set.[N].job_type
    string    作业类型
  result_set.[N].rec_id
    string    rec编号
  result_set.[N].rec_type
    string    rec类型
  result_set.[N].scene_id
    string    场景编号
  result_set.[N].table_name
    string    表名
  result_set.[N].workspace_id
    string    工作空间编号
  is_success
    boolean    是否成功
  message
    string    返回消息（请求成功时，不返回此字段）
  error_code
    string    错误码（请求成功时，不返回此字段）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": true,
  "result_set": [
    {
      "availability": 1,
      "category": "RECALL",
      "job_id": "929d25d76a6f45b3a06490074949484b",
      "job_type": "ItemCf",
      "rec_id": "22ab62118c404a668232ba43fb8b762c",
      "rec_type": "UIREC",
      "scene_id": "c27aea2b50004187a36fdbd136368895",
      "table_name": "r4-UIREC",
      "workspace_id": "a79b01afa69d4ddc943aa3423fc43531"
    },
    {
      "availability": 1,
      "category": "RECALL",
      "job_id": "2bb9cce018364e9992537d0776009222",
      "job_type": "AttributeMatch",
      "rec_id": "382af563b5bf454c9242b9989f95d120",
      "rec_type": "UIREC",
      "scene_id": "c27aea2b50004187a36fdbd136368895",
      "table_name": "r2-UIREC",
      "workspace_id": "a79b01afa69d4ddc943aa3423fc43531"
    },
    {
      "availability": 1,
      "category": "RECALL",
      "job_id": "0516d537a82c460caf2b78ebd638eb3b",
      "job_type": "ItemCf",
      "rec_id": "d01e9e29aa64473da12a04f6b4e3a3f1",
      "rec_type": "UIREC",
      "scene_id": "c27aea2b50004187a36fdbd136368895",
      "table_name": "ab-UIREC",
      "workspace_id": "a79b01afa69d4ddc943aa3423fc43531"
    },
    {
      "availability": 1,
      "category": "RECALL",
      "job_id": "f79e55ca4e314d4188fab3045554efa8",
      "job_type": "BhvHistory",
      "rec_id": "d05955af59bf4b09b2539308434ebd97",
      "rec_type": "UIREC",
      "scene_id": "c27aea2b50004187a36fdbd136368895",
      "table_name": "r3-UIREC",
      "workspace_id": "a79b01afa69d4ddc943aa3423fc43531"
    },
    {
      "availability": 1,
      "category": "RECALL",
      "job_id": "ca3fa69dbbaa4dcea3a0f5d466af0742",
      "job_type": "ItemCf",
      "rec_id": "d9a317a2f1bb46fc8a25096a310108d6",
      "rec_type": "UIREC",
      "scene_id": "c27aea2b50004187a36fdbd136368895",
      "table_name": "a-UIREC",
      "workspace_id": "a79b01afa69d4ddc943aa3423fc43531"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
