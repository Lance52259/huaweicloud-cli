# CreateCentralNetworkPolicy

创建一份只读的中心网络的策略。如果您有策略文档内容改动，需要基于此版本重新创建一个新版本的策略。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/gcn/central-network/{{central_network_id}}/policies`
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
  --central_network_policy_document.default_plane
    required    string    body    中心网络默认平面的名称。
  --central_network_policy_document.planes.[N]
    required    array<string>    body    中心网络平面文档。
  --central_network_policy_document.er_instances.[N]
    optional    array<string>    body    中心网络实例详情。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CC CreateCentralNetworkPolicy/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC CreateCentralNetworkPolicy/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "central_network_policy_document": {
      "default_plane": "default-plane",
      "er_instances": [
        {}
      ],
      "planes": [
        {}
      ]
    }
  },
  "path": {
    "central_network_id": "b3983675-4c10-46b0-b451-ab2280b025d5",
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CC CreateCentralNetworkPolicy/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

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
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "central_network_policy": {
    "central_network_id": "e096c86f-817c-418c-945c-6b1d8860a15d",
    "created_at": "2023-10-09T06:22:40.857Z",
    "document": {
      "default_plane": "default-plane",
      "er_instances": [
        {
          "enterprise_router_id": "395b0884-aab4-4bf0-8cb8-7f2da26708dd",
          "project_id": "XXX",
          "region_id": "region-abc"
        }
      ],
      "planes": [
        {
          "associate_er_tables": [
            {
              "enterprise_router_id": "395b0884-aab4-4bf0-8cb8-7f2da26708dd",
              "enterprise_router_table_id": "cc542128-5c2d-402a-8960-53bb2ed9484e",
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
    "id": "f03478aa-3975-4ca7-9fb2-b49428a01636",
    "is_applied": true,
    "state": "AVAILABLE",
    "version": 1
  },
  "request_id": "76bfd2b0d492d0e479fbbd3981869c12"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
