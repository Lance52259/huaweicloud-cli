# ListVPCTopos

查询指定VPC中的拓扑信息。


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/orchestration/v3.0/fcvpc/vpcs/{{vpc_id}}/topos`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言信息。
  --vpc_id
    required    string    path    VPC ID。
  --cloud_infra_id
    required    string    query    云资源池ID。
```

## 请求示例

```bash
hcloud ManageOneSCHCS ListVPCTopos --cli-profile=profileName --vpc_id=value --cloud_infra_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "network_info_list": [
    {
      "id": "2fc25601-a49d-4d95-ad24-6096d06903e9",
      "name": "network_291d",
      "status": "ACTIVE",
      "vlan": 26,
      "vm_info": [
        {
          "id": "cce18bb9-2b65-4de0-ac47-88481bbf685b",
          "name": "ecs-01",
          "nic_info": [
            {
              "ipv4": [
                "192.168.1.10"
              ],
              "ipv6": []
            }
          ],
          "status": "ACTIVE"
        }
      ]
    },
    {
      "id": "bbe18bb9-2b65-4de0-ac47-88481bbf619b",
      "name": "network_e2df",
      "status": "ACTIVE",
      "vlan": 25,
      "vm_info": []
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
