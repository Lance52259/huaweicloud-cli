# ShowPolicy

查询策略视图对象

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/policys/{{policy_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Secmaster-Version
    required    string    header    服务版本，例如25.5.0
  --policy_id
    required    string    path    **参数解释：**
    策略id
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --workspace_id
    required    string    path    **参数解释：**
    工作空间id。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

```bash
hcloud SecMaster ShowPolicy/v1 --cli-profile=profileName --project_id=value --X-Secmaster-Version=value --policy_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    返回编码
  message
    string    返回信息
  data
    object    返回数据
  request_id
    string    请求ID
  success
    boolean    成功状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "00000000",
  "data": {
    "aggs_data_objects": [],
    "create_time": "2025-12-04T14:58:50.256Z+0800",
    "data_object": {
      "block_age": {
        "is_block_ageing": false
      },
      "block_target": "1.1.1.1",
      "create_time": "2025-12-04T14:58:50.256Z+0800",
      "creator_id": "b40b54b1f27a4224aa0c95ede5b5a46a",
      "creator_name": "userName",
      "dataclass_id": "fcd0d00a-18a2-39f8-854d-49e86f5c5b10",
      "defense_policy_object": {
        "defense_block_status": "SUCCESS",
        "defense_connection_id": "9a9d7deb-c8e0-3adb-b9ac-14b2f0944798",
        "defense_connection_name": "VPC",
        "defense_connection_region_id": "regionId",
        "defense_connection_region_name": "regionId",
        "defense_id": "6d26ccce-6232-4a25-9503-738f782c20dd",
        "defense_modifier_id": "b40b54b1f27a4224aa0c95ede5b5a46a",
        "defense_modifier_name": "userName",
        "defense_policy_id": "6f4465f2-4cf7-4b3a-93ce-7de24bcece7d",
        "defense_policy_name": "SecMaster_Group_IPv4_INGRESS_BLOCK0",
        "defense_type": "VPC",
        "defense_update_time": "2025-12-04T14:58:50.136+08:00",
        "target_enterprise_id": "0",
        "target_enterprise_name": "default",
        "target_project_id": "15645222e8744afa985c93dab6341da6",
        "target_project_name": "regionId"
      },
      "description": "",
      "domain_id": "ac7438b990ef4a37b741004eb45e8bf4",
      "domain_name": "domainName",
      "environment": {
        "domain_id": "ac7438b990ef4a37b741004eb45e8bf4",
        "domain_name": "domainName",
        "project_id": "15645222e8744afa985c93dab6341da6",
        "project_name": "regionId",
        "region_id": "regionId",
        "region_name": "regionId",
        "vendor_type": "Cloud"
      },
      "id": "3283560a-6282-4d5e-9d12-8e8655881f92",
      "is_deleted": false,
      "labels": "",
      "modifier_id": "b40b54b1f27a4224aa0c95ede5b5a46a",
      "modifier_name": "userName",
      "policy_category": "BLOCK",
      "policy_direction": "INGRESS",
      "policy_task_id": "82516118-b0cc-42f4-98e0-8421dcd4cade",
      "policy_task_name": "userName-VPC-20251204145850",
      "policy_type": {
        "category": "defense direction",
        "id": "4d67fe756fcefbf60337e5c8debdff6d",
        "policy_type": "Source Ip"
      },
      "project_id": "15645222e8744afa985c93dab6341da6",
      "region_id": "regionId",
      "trigger_flag": true,
      "update_time": "2025-12-04T14:58:52.534Z+0800",
      "workspace_id": "ea956472-44a9-47d6-808b-03b95d06f355"
    },
    "dataclass_ref": {
      "id": "fcd0d00a-18a2-39f8-854d-49e86f5c5b10",
      "name": "Policy"
    },
    "format_version": 0,
    "id": "3283560a-6282-4d5e-9d12-8e8655881f92",
    "project_id": "",
    "update_time": "2025-12-04T14:58:52.534Z+0800",
    "version": 0,
    "workspace_id": ""
  },
  "message": "",
  "request_id": "",
  "success": true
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
