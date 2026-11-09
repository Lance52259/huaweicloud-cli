# ShowMapperList

查询映射列表

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/mappings/mappers/search`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    **参数解释**:
    工作空间ID
    **取值范围**:
    不涉及
  --mapping_id
    required    string    body    映射id
  --dataclass_id
    optional    string    body    映射id
  --datasource_instance_id
    optional    string    body    映射id
  --end_time
    optional    string    body    结束时间
  --has_preprocess_rule
    optional    boolean    body    是否配置预处理规则
  --limit
    optional    integer    body    **参数解释**:
    当前页码
    **约束限制**:
    不涉及
  --name
    optional    string    body    名称
  --offset
    optional    integer    body    **参数解释：**
    偏移量
    **约束限制：**
    0-10000
    **取值范围：**
    不涉及
    **默认取值：**
    0
  --project_id
    optional    string    body    映射id
  --start_time
    optional    string    body    开始时间
  --status
    optional    string    body    状态(enabled，disabled)
  --workspace_id
    optional    string    body    映射id
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster ShowMapperList/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ShowMapperList/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "dataclass_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
    "datasource_instance_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
    "end_time": "string",
    "has_preprocess_rule": true,
    "limit": 0,
    "mapping_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
    "name": "暴力破解分类映射",
    "offset": 0,
    "project_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
    "start_time": "string",
    "status": "enabled",
    "workspace_id": "38173e29-ba56-404e-84d7-71ca33d0e416"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster ShowMapperList/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    **参数解释**:
    错误码
    **取值范围**:
    不涉及
  message
    string    **参数解释**:
    错误描述
    **取值范围**:
    不涉及
  size
    integer    分页查询数据大小
  page
    integer    当前页码
  total
    integer    总数
  data.[N].id
    string    映射id
  data.[N].name
    string    名称
  data.[N].project_id
    string    映射id
  data.[N].workspace_id
    string    映射id
  data.[N].dataclass_id
    string    映射id
  data.[N].dataclass_name
    string    数据类名称
  data.[N].mapper_type_id
    string    映射id
  data.[N].mapping_id
    string    映射id
  data.[N].create_time
    string    创建时间
  data.[N].creator_id
    string    创建者id
  data.[N].creator_name
    string    创建者名称
  data.[N].update_time
    string    更新时间
  data.[N].modifier_id
    string    修改者id
  data.[N].modifier_name
    string    修改者名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "00000000",
  "data": [
    {
      "create_time": "2026-01-07T18:12:34.000Z+0800",
      "creator_id": "system",
      "creator_name": "system",
      "dataclass_id": "870692ea-a6b3-3fdd-afc1-84f97aa6b078",
      "dataclass_name": "Alert",
      "id": "00e83bf8-8201-3409-8f6b-64914b2ea2c4",
      "mapper_type_id": "9039fdc3c6ec70b2de9892baa249cd5c",
      "mapping_id": "6322b307-5a82-3287-a975-03b620408987",
      "modifier_id": "",
      "modifier_name": "",
      "name": "Redis Vulnerability Exploit",
      "project_id": "15645222e8744afa985c93dab6341da6",
      "update_time": "2026-01-07T18:12:34.000Z+0800",
      "workspace_id": "57b5073d-9026-423f-96c3-2f427e5c008f"
    },
    {
      "create_time": "2026-01-07T18:12:34.000Z+0800",
      "creator_id": "system",
      "creator_name": "system",
      "dataclass_id": "870692ea-a6b3-3fdd-afc1-84f97aa6b078",
      "dataclass_name": "Alert",
      "id": "0388cdef-df19-326b-aad7-dc487280ce35",
      "mapper_type_id": "9e02d574bccbbdffb7d0bd8601af8e11",
      "mapping_id": "6322b307-5a82-3287-a975-03b620408987",
      "modifier_id": "",
      "modifier_name": "",
      "name": "Abnormal External Behavior",
      "project_id": "15645222e8744afa985c93dab6341da6",
      "update_time": "2026-01-07T18:12:34.000Z+0800",
      "workspace_id": "57b5073d-9026-423f-96c3-2f427e5c008f"
    },
    {
      "create_time": "2026-01-07T18:12:34.000Z+0800",
      "creator_id": "system",
      "creator_name": "system",
      "dataclass_id": "870692ea-a6b3-3fdd-afc1-84f97aa6b078",
      "dataclass_name": "Alert",
      "id": "044bbf04-1d15-3729-a2d7-1d60320217d3",
      "mapper_type_id": "5ff338de709f487e0543bc89c92b1af5",
      "mapping_id": "6322b307-5a82-3287-a975-03b620408987",
      "modifier_id": "",
      "modifier_name": "",
      "name": "Process Injection",
      "project_id": "15645222e8744afa985c93dab6341da6",
      "update_time": "2026-01-07T18:12:34.000Z+0800",
      "workspace_id": "57b5073d-9026-423f-96c3-2f427e5c008f"
    },
    {
      "create_time": "2026-01-07T18:12:34.000Z+0800",
      "creator_id": "system",
      "creator_name": "system",
      "dataclass_id": "870692ea-a6b3-3fdd-afc1-84f97aa6b078",
      "dataclass_name": "Alert",
      "id": "0cecf3bd-d901-3d08-ba94-6e69bfd035fa",
      "mapper_type_id": "4d9de9c399e5198b8f12d93f6f9855ae",
      "mapping_id": "6322b307-5a82-3287-a975-03b620408987",
      "modifier_id": "",
      "modifier_name": "",
      "name": "Command Execution",
      "project_id": "15645222e8744afa985c93dab6341da6",
      "update_time": "2026-01-07T18:12:34.000Z+0800",
      "workspace_id": "57b5073d-9026-423f-96c3-2f427e5c008f"
    },
    {
      "create_time": "2026-01-07T18:12:34.000Z+0800",
      "creator_id": "system",
      "creator_name": "system",
      "dataclass_id": "870692ea-a6b3-3fdd-afc1-84f97aa6b078",
      "dataclass_name": "Alert",
      "id": "10cec3e2-e251-3eba-a40b-e1e7993a13a7",
      "mapper_type_id": "8561b4944811316c832a47cf7fee3520",
      "mapping_id": "6322b307-5a82-3287-a975-03b620408987",
      "modifier_id": "",
      "modifier_name": "",
      "name": "Remote Code Execution",
      "project_id": "15645222e8744afa985c93dab6341da6",
      "update_time": "2026-01-07T18:12:34.000Z+0800",
      "workspace_id": "57b5073d-9026-423f-96c3-2f427e5c008f"
    }
  ],
  "message": "",
  "page": 0,
  "size": 5,
  "total": 71
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
