# ListExternalNetworks

查询云资源池下外部网络列表。

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/serviceaccess/v3.0/external-networks`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --cloud_infra_id
    required    string    query    云资源池ID。
  --network_id
    optional    string    query    外部网络的ID。
```

## 请求示例

```bash
hcloud ManageOneOCHCS ListExternalNetworks --cli-profile=profileName --cloud_infra_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "external_networks": [
    {
      "az_tags": [
        "ironic.type2",
        "kvm.type2"
      ],
      "description": "",
      "group_tag": "group1",
      "id": "2f17556c-8a30-4983-8011-00c4a3e6dc80",
      "name": "extnet01",
      "outlet_tags": [
        "Internet"
      ],
      "physical_network": "physnet1",
      "status": "READY",
      "vlans": [
        0
      ]
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
