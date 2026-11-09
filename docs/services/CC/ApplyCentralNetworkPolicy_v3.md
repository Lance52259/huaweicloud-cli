# ApplyCentralNetworkPolicy

应用中心网络策略。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/gcn/central-network/{{central_network_id}}/policies/{{policy_id}}/apply`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --central_network_id
    required    string    path    中心网络的ID。
  --domain_id
    required    string    path    账号ID。
  --policy_id
    required    string    path    网络策略ID。
```

## 请求示例

```bash
hcloud CC ApplyCentralNetworkPolicy/v3 --cli-profile=profileName --central_network_id=value --domain_id=value --policy_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  request_id
    string    请求ID。
  central_network_policy.id
    string    实例ID。
  central_network_policy.created_at
    string    实例创建时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  central_network_policy.domain_id
    string    实例所属账号ID。
  central_network_policy.state
    string    中心网络策略状态。
    - AVAILABLE (可用)
    - CANCELING (取消中)
    - APPLYING (应用中)
    - FAILED (失败)
    - DELETED (已删除)
  central_network_policy.central_network_id
    string    中心网络ID。
  central_network_policy.document_template_version
    string    文档模板版本。
    - 2022.08.30 (2022.08.30)
  central_network_policy.is_applied
    boolean    是否被应用。
  central_network_policy.version
    integer    中心网络策略的版本。
  central_network_policy.document.default_plane
    string    中心网络默认平面的名称。
  central_network_policy.document.planes.[N]
    array<string>    中心网络平面文档。
  central_network_policy.document.er_instances.[N]
    array<string>    中心网络实例详情。
  central_network_policy_change_set.[N].operation_id
    string    实例状态。
    - CreateCentralNetworkPlane: 新增中心网络平面
    - DeleteCentralNetworkPlane: 移除中心网络平面
    - UpdateCentralNetworkPlane: 更新中心网络平面
    - CreateCentralNetworkErInstance: 新增中心网络ER实例
    - DeleteCentralNetworkErInstance: 移除中心网络ER实例
    - CreateCentralNetworkErConnection: 新增中心网络ER连接
    - DeleteCentralNetworkErConnection: 移除中心网络ER连接
    - CreateCentralNetworkErTable: 新增中心网络ER路由表
    - DeleteCentralNetworkErTable: 移除中心网络ER路由表
    - SwitchCentralNetworkErTable: 切换中心网络ER路由表
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "central_network_policy": {
    "central_network_id": "e096c86f-817c-418c-945c-6b1d8860a15d",
    "created_at": "2023-10-09T07:00:33.663Z",
    "document": {
      "default_plane": "default-plane",
      "er_instances": [
        {
          "enterprise_router_id": "c73b26b7-33f0-438d-b440-8e87dfe6fef9",
          "project_id": "XXX",
          "region_id": "region-abc"
        }
      ],
      "planes": [
        {
          "associate_er_tables": [
            {
              "enterprise_router_id": "c73b26b7-33f0-438d-b440-8e87dfe6fef9",
              "enterprise_router_table_id": "c0d51f20-0313-40f7-a74e-9dccb5da21c0",
              "project_id": "XXX",
              "region_id": "region-abc"
            }
          ],
          "name": "default-plane"
        }
      ]
    },
    "document_template_version": "2022.08.30",
    "domain_id": "XXX",
    "id": "ff51f460-4bbe-4385-b2c4-efbe3318076f",
    "is_applied": false,
    "state": "APPLYING",
    "version": 2
  },
  "central_network_policy_change_set": [
    {
      "newest_central_network_plane": {
        "associate_er_tables": [
          {
            "enterprise_router_id": "c73b26b7-33f0-438d-b440-8e87dfe6fef9",
            "enterprise_router_table_id": "c0d51f20-0313-40f7-a74e-9dccb5da21c0",
            "project_id": "XXX",
            "region_id": "region-abc"
          }
        ],
        "is_default": true,
        "name": "default-plane"
      },
      "operation_id": "UpdateCentralNetworkPlane",
      "original_central_network_plane": {
        "associate_er_tables": [
          {
            "enterprise_router_id": "395b0884-aab4-4bf0-8cb8-7f2da26708dd",
            "enterprise_router_table_id": "cc542128-5c2d-402a-8960-53bb2ed9484e",
            "project_id": "XXX",
            "region_id": "region-abc"
          }
        ],
        "is_default": true,
        "name": "default-plane"
      }
    },
    {
      "create_central_network_er_instance": {
        "enterprise_router_id": "c73b26b7-33f0-438d-b440-8e87dfe6fef9",
        "project_id": "XXX",
        "region_id": "region-abc"
      },
      "operation_id": "CreateCentralNetworkErInstance"
    },
    {
      "delete_central_network_er_instance": {
        "enterprise_router_id": "395b0884-aab4-4bf0-8cb8-7f2da26708dd",
        "project_id": "XXX",
        "region_id": "region-abc"
      },
      "operation_id": "DeleteCentralNetworkErInstance"
    },
    {
      "central_network_plane_name": "default-plane",
      "create_central_network_er_connection": [
        {
          "enterprise_router_id": "c9c9c756-6984-4866-bab7-5b55c81594bd",
          "enterprise_router_table_id": "58613052-f9d4-4fa4-a3f0-6d6873190826",
          "project_id": "XXX",
          "region_id": "region-abc-1"
        },
        {
          "enterprise_router_id": "58fad9c1-b4bd-4622-84e4-a0fcb2423601",
          "enterprise_router_table_id": "a5347056-e29f-4192-9256-e151c61f854c",
          "project_id": "8d01a037388442f6a2e435f4f30860a3",
          "region_id": "region-abc-2"
        }
      ],
      "index": 0,
      "operation_id": "CreateCentralNetworkErConnection"
    },
    {
      "central_network_plane_name": "default-plane",
      "delete_central_network_er_connection": [
        {
          "enterprise_router_id": "c9c9c756-6984-4866-bab7-5b55c81594bd",
          "enterprise_router_table_id": "58613052-f9d4-4fa4-a3f0-6d6873190826",
          "project_id": "XXX",
          "region_id": "region-abc-1"
        },
        {
          "enterprise_router_id": "58fad9c1-b4bd-4622-84e4-a0fcb2423601",
          "enterprise_router_table_id": "a5347056-e29f-4192-9256-e151c61f854c",
          "project_id": "8d01a037388442f6a2e435f4f30860a3",
          "region_id": "region-abc-2"
        }
      ],
      "index": 1,
      "operation_id": "DeleteCentralNetworkErConnection"
    },
    {
      "central_network_plane_name": "default-plane",
      "create_central_network_er_table": {
        "enterprise_router_id": "c73b26b7-33f0-438d-b440-8e87dfe6fef9",
        "enterprise_router_table_id": "c0d51f20-0313-40f7-a74e-9dccb5da21c0",
        "project_id": "XXX",
        "region_id": "region-abc"
      },
      "operation_id": "CreateCentralNetworkErTable"
    },
    {
      "central_network_plane_name": "default-plane",
      "delete_central_network_er_table": {
        "enterprise_router_id": "395b0884-aab4-4bf0-8cb8-7f2da26708dd",
        "enterprise_router_table_id": "cc542128-5c2d-402a-8960-53bb2ed9484e",
        "project_id": "XXX",
        "region_id": "region-abc"
      },
      "operation_id": "DeleteCentralNetworkErTable"
    },
    {
      "central_network_plane_name": "default-plane",
      "operation_id": "SwitchCentralNetworkErTable",
      "switch_central_network_er_table": {
        "enterprise_router_id": "5cc75ed0-bd6c-3af4-663b-caba3315bb08",
        "new_enterprise_router_table_id": "b705f49e-df88-eaf3-3aeb-95d534138158",
        "original_enterprise_router_table_id": "b705f49e-df88-eaf3-3aeb-95d534138156",
        "project_id": "XXX",
        "region_id": "region-abc"
      }
    }
  ],
  "request_id": "edb137a2c46c5bda0409833359bb649b"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
