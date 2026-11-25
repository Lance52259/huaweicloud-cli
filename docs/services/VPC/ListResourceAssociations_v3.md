# ListResourceAssociations

网卡等资源可以关联高阶服务的资源实例，如ELB，您可以通过此接口查询资源关联的实例信息列表，包括资源和实例的类型、ID和所属的项目ID。

- 云服务：VPC（VPC）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/vpc/resource-associations`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    optional    array<string>    query    **参数解释**：
    实例ID，填写后按照ID进行过滤，支持传入多个ID过滤。
    **取值范围**：
    ELB实例的ID。
  --instance_project_id
    optional    string    query    **参数解释**：
    实例所属的项目ID，填写后按照项目ID进行过滤。
    **取值范围**：
    不涉及。
  --instance_type
    optional    array<string>    query    **参数解释**：
    实例的类型，填写后按照实例类型进行过滤，支持传入多个实例类型过滤。
    **取值范围**：
    - ELB：ELB实例。
  --limit
    optional    integer    query    **参数解释**：
    每页返回的个数。
    **取值范围**：
    0-2000。
  --marker
    optional    string    query    **参数解释**：
    分页查询起始的资源ID，为空时查询第一页。
    **取值范围**：
    带“-”的标准UUID格式。
  --resource_id
    optional    array<string>    query    **参数解释**：
    资源ID，填写后按照ID进行过滤，支持传入多个ID过滤。
    **取值范围**：
    弹性网卡/辅助弹性网卡的资源ID。
  --resource_project_id
    optional    string    query    **参数解释**：
    资源所属的项目ID，填写后按照项目ID进行过滤。
    **取值范围**：
    不涉及。
  --resource_type
    optional    array<string>    query    **参数解释**：
    资源的类型，填写后按照资源类型进行过滤，支持传入多个资源类型过滤。
    **取值范围**：
    - port：弹性网卡。
    - subeni：辅助弹性网卡。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud VPC ListResourceAssociations/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC ListResourceAssociations/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "instance_id": [
      "value1"
    ],
    "instance_project_id": "value",
    "instance_type": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "resource_id": [
      "value1"
    ],
    "resource_project_id": "value",
    "resource_type": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud VPC ListResourceAssociations/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    **参数解释**：
    请求ID。
    **取值范围**：
    不涉及。
  resource_associations.[N].id
    string    **参数解释**：
    资源和实例关联关系的ID。
    **取值范围**：
    不涉及。
  resource_associations.[N].resource_id
    string    **参数解释**：
    资源ID。
    **取值范围**：
    不涉及。
  resource_associations.[N].resource_type
    string    **参数解释**：
    资源类型。
    **取值范围**：
    - port：弹性网卡。
    - subeni：辅助弹性网卡。
  resource_associations.[N].resource_project_id
    string    **参数解释**：
    资源所属的项目ID。
    **取值范围**：
    不涉及。
  resource_associations.[N].instance_id
    string    **参数解释**：
    实例ID。
    **取值范围**：
    不涉及。
  resource_associations.[N].instance_type
    string    **参数解释**：
    实例类型。
    **取值范围**：
    - ELB：ELB实例。
  resource_associations.[N].instance_project_id
    string    **参数解释**：
    实例所属的项目ID。
    **取值范围**：
    不涉及。
  page_info.previous_marker
    string    当前页第一条记录
  page_info.current_count
    integer    当前页总数
  page_info.next_marker
    string    当前页最后一条记录，最后一页时无next_marker字段
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 2,
    "previous_marker": "4aa73aa9-9402-461a-8cf0-31c8e6b612d1"
  },
  "request_id": "7bf6704ac786da56fc1c517b5abd19b2",
  "resource_associations": [
    {
      "id": "4aa73aa9-9402-461a-8cf0-31c8e6b612d1",
      "instance_id": "80489e14-30c2-4c60-a486-bdc1809740e5",
      "instance_project_id": "5e122060ce2840e39c765feb7e6d5b6b",
      "instance_type": "ELB",
      "resource_id": "c5fcc0cd-d025-41d6-8021-43d155e01031",
      "resource_project_id": "5e122060ce2840e39c765feb7e6d5b6b",
      "resource_type": "subeni"
    },
    {
      "id": "23775f49-927b-44b9-acba-5ddd1a53c187",
      "instance_id": "73980090-c383-4510-bfa2-433149a5b298",
      "instance_project_id": "5e122060ce2840e39c765feb7e6d5b6b",
      "instance_type": "ELB",
      "resource_id": "c5fcc0cd-d025-41d6-8021-43d155e01031",
      "resource_project_id": "5e122060ce2840e39c765feb7e6d5b6b",
      "resource_type": "subeni"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
